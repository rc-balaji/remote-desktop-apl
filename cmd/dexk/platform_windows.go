//go:build windows

package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

const (
	SRCCOPY                = 0x00CC0020
	CAPTUREBLT             = 0x40000000
	DIB_RGB_COLORS         = 0
	BI_RGB                 = 0
	SM_CXSCREEN            = 0
	SM_CYSCREEN            = 1
	MB_YESNO               = 0x00000004
	MB_ICONQUESTION        = 0x00000020
	MB_SETFOREGROUND       = 0x00010000
	IDYES                  = 6
	MOUSEEVENTF_MOVE       = 0x0001
	MOUSEEVENTF_ABSOLUTE   = 0x8000
	MOUSEEVENTF_LEFTDOWN   = 0x0002
	MOUSEEVENTF_LEFTUP     = 0x0004
	MOUSEEVENTF_RIGHTDOWN  = 0x0008
	MOUSEEVENTF_RIGHTUP    = 0x0010
	MOUSEEVENTF_MIDDLEDOWN = 0x0020
	MOUSEEVENTF_MIDDLEUP   = 0x0040
	MOUSEEVENTF_WHEEL      = 0x0800
	MOUSEEVENTF_HWHEEL     = 0x1000
	INPUT_MOUSE            = 0
	INPUT_KEYBOARD         = 1
	KEYEVENTF_KEYUP        = 0x0002
	KEYEVENTF_UNICODE      = 0x0004
	CF_UNICODETEXT         = 13
	GMEM_MOVEABLE          = 0x0002
	GMEM_ZEROINIT          = 0x0040
	CURSOR_SHOWING         = 0x00000001
	DI_NORMAL              = 0x0003
	WS_EX_LAYERED          = 0x00080000
	WS_EX_TRANSPARENT      = 0x00000020
	WS_EX_TOPMOST          = 0x00000008
	WS_EX_TOOLWINDOW       = 0x00000080
	WS_EX_NOACTIVATE       = 0x08000000
	WS_POPUP               = 0x80000000
	SW_SHOWNOACTIVATE      = 4
	LWA_COLORKEY           = 0x00000001
	WDA_EXCLUDEFROMCAPTURE = 0x00000011
	WM_PAINT               = 0x000F
	WM_TIMER               = 0x0113
	WM_ERASEBKGND          = 0x0014
	WM_NCHITTEST           = 0x0084
	HTTRANSPARENT          = -1
	TRANSPARENT_BK         = 1
	PS_SOLID               = 0
)

type BITMAPINFOHEADER struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type POINT struct{ X, Y int32 }
type RECT struct{ Left, Top, Right, Bottom int32 }
type MSG struct {
	HWnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             POINT
	LPrivate       uint32
}
type PAINTSTRUCT struct {
	Hdc                uintptr
	Erase              int32
	RcPaint            RECT
	Restore, IncUpdate int32
	Reserved           [32]byte
}
type WNDCLASSEXW struct {
	Size                               uint32
	Style                              uint32
	WndProc                            uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	IconSm                             uintptr
}
type CURSORINFO struct {
	Size      uint32
	Flags     uint32
	Cursor    uintptr
	ScreenPos POINT
}

type RGBQUAD struct{ Blue, Green, Red, Reserved byte }
type BITMAPINFO struct {
	BmiHeader BITMAPINFOHEADER
	BmiColors [1]RGBQUAD
}

type MOUSEINPUT struct {
	Dx, Dy      int32
	MouseData   uint32
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

type KEYBDINPUT struct {
	WVk         uint16
	WScan       uint16
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

type INPUT struct {
	Type uint32
	_pad uint32
	Data [32]byte
}

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	iphlpapi = syscall.NewLazyDLL("iphlpapi.dll")

	pGetSystemMetrics           = user32.NewProc("GetSystemMetrics")
	pGetDC                      = user32.NewProc("GetDC")
	pReleaseDC                  = user32.NewProc("ReleaseDC")
	pSetCursorPos               = user32.NewProc("SetCursorPos")
	pGetCursorInfo              = user32.NewProc("GetCursorInfo")
	pGetCursorPos               = user32.NewProc("GetCursorPos")
	pDrawIconEx                 = user32.NewProc("DrawIconEx")
	pSendInput                  = user32.NewProc("SendInput")
	pMessageBoxW                = user32.NewProc("MessageBoxW")
	pOpenClipboard              = user32.NewProc("OpenClipboard")
	pCloseClipboard             = user32.NewProc("CloseClipboard")
	pEmptyClipboard             = user32.NewProc("EmptyClipboard")
	pSetClipboardData           = user32.NewProc("SetClipboardData")
	pGetClipboardData           = user32.NewProc("GetClipboardData")
	pIsClipboardFormatAvailable = user32.NewProc("IsClipboardFormatAvailable")
	pRegisterClassExW           = user32.NewProc("RegisterClassExW")
	pCreateWindowExW            = user32.NewProc("CreateWindowExW")
	pDefWindowProcW             = user32.NewProc("DefWindowProcW")
	pShowWindow                 = user32.NewProc("ShowWindow")
	pSetLayeredWindowAttributes = user32.NewProc("SetLayeredWindowAttributes")
	pSetWindowDisplayAffinity   = user32.NewProc("SetWindowDisplayAffinity")
	pSetTimer                   = user32.NewProc("SetTimer")
	pGetMessageW                = user32.NewProc("GetMessageW")
	pTranslateMessage           = user32.NewProc("TranslateMessage")
	pDispatchMessageW           = user32.NewProc("DispatchMessageW")
	pInvalidateRect             = user32.NewProc("InvalidateRect")
	pBeginPaint                 = user32.NewProc("BeginPaint")
	pEndPaint                   = user32.NewProc("EndPaint")
	pGetClientRect              = user32.NewProc("GetClientRect")
	pFillRect                   = user32.NewProc("FillRect")
	pSetWindowPos               = user32.NewProc("SetWindowPos")

	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pStretchBlt             = gdi32.NewProc("StretchBlt")
	pSetStretchBltMode      = gdi32.NewProc("SetStretchBltMode")
	pGetDIBits              = gdi32.NewProc("GetDIBits")
	pCreatePen              = gdi32.NewProc("CreatePen")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pPolygon                = gdi32.NewProc("Polygon")
	pEllipse                = gdi32.NewProc("Ellipse")
	pTextOutW               = gdi32.NewProc("TextOutW")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pSetBkMode              = gdi32.NewProc("SetBkMode")

	pGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	pGlobalLock       = kernel32.NewProc("GlobalLock")
	pGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	pGlobalFree       = kernel32.NewProc("GlobalFree")
	pGlobalSize       = kernel32.NewProc("GlobalSize")
	pRtlMoveMemory    = kernel32.NewProc("RtlMoveMemory")
	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")

	pGetBestInterface = iphlpapi.NewProc("GetBestInterface")
)

type ScreenCapturer struct {
	maxW    int
	sw, sh  int
	ow, oh  int
	memDC   uintptr
	bmp     uintptr
	oldBmp  uintptr
	buf     []byte
	rgba    *image.RGBA
	encoded bytes.Buffer
}

func newScreenCapturer(maxW int) (*ScreenCapturer, error) {
	c := &ScreenCapturer{maxW: maxW}
	if err := c.ensure(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *ScreenCapturer) SetMaxWidth(maxW int) {
	if maxW < 960 {
		maxW = 960
	}
	if maxW > 3840 {
		maxW = 3840
	}
	if c.maxW != maxW {
		c.maxW = maxW
		c.Close()
	}
}

func (c *ScreenCapturer) ensure() error {
	sw, sh := screenWidth(), screenHeight()
	if sw <= 0 || sh <= 0 {
		return errors.New("invalid screen size")
	}
	ow, oh := sw, sh
	if sw > c.maxW {
		ow = c.maxW
		oh = sh * c.maxW / sw
	}
	if c.memDC != 0 && c.sw == sw && c.sh == sh && c.ow == ow && c.oh == oh {
		return nil
	}
	c.Close()
	screenDC, _, _ := pGetDC.Call(0)
	if screenDC == 0 {
		return errors.New("GetDC failed")
	}
	defer pReleaseDC.Call(0, screenDC)
	memDC, _, _ := pCreateCompatibleDC.Call(screenDC)
	if memDC == 0 {
		return errors.New("CreateCompatibleDC failed")
	}
	bmp, _, _ := pCreateCompatibleBitmap.Call(screenDC, uintptr(ow), uintptr(oh))
	if bmp == 0 {
		pDeleteDC.Call(memDC)
		return errors.New("CreateCompatibleBitmap failed")
	}
	old, _, _ := pSelectObject.Call(memDC, bmp)
	c.sw, c.sh, c.ow, c.oh = sw, sh, ow, oh
	c.memDC, c.bmp, c.oldBmp = memDC, bmp, old
	c.buf = make([]byte, ow*oh*4)
	c.rgba = image.NewRGBA(image.Rect(0, 0, ow, oh))
	return nil
}

func (c *ScreenCapturer) Close() {
	if c.memDC != 0 {
		if c.oldBmp != 0 {
			pSelectObject.Call(c.memDC, c.oldBmp)
		}
		if c.bmp != 0 {
			pDeleteObject.Call(c.bmp)
		}
		pDeleteDC.Call(c.memDC)
	}
	c.memDC, c.bmp, c.oldBmp = 0, 0, 0
	c.buf, c.rgba = nil, nil
}

func sampledFrameHash(buf []byte) uint64 {
	const offset = uint64(1469598103934665603)
	const prime = uint64(1099511628211)
	h := offset
	step := 128
	if len(buf) < step {
		step = 4
	}
	for i := 0; i+2 < len(buf); i += step {
		h ^= uint64(buf[i])
		h *= prime
		h ^= uint64(buf[i+1])
		h *= prime
		h ^= uint64(buf[i+2])
		h *= prime
	}
	return h
}

func (c *ScreenCapturer) CaptureJPEG(quality int, previousHash uint64, force bool) ([]byte, int, int, uint64, bool, error) {
	if err := c.ensure(); err != nil {
		return nil, 0, 0, 0, false, err
	}
	screenDC, _, _ := pGetDC.Call(0)
	if screenDC == 0 {
		return nil, 0, 0, 0, false, errors.New("GetDC failed")
	}
	defer pReleaseDC.Call(0, screenDC)
	var r uintptr
	if c.ow != c.sw || c.oh != c.sh {
		pSetStretchBltMode.Call(c.memDC, 4)
		r, _, _ = pStretchBlt.Call(c.memDC, 0, 0, uintptr(c.ow), uintptr(c.oh), screenDC, 0, 0, uintptr(c.sw), uintptr(c.sh), SRCCOPY)
	} else {
		r, _, _ = pBitBlt.Call(c.memDC, 0, 0, uintptr(c.ow), uintptr(c.oh), screenDC, 0, 0, SRCCOPY)
	}
	if r == 0 {
		return nil, 0, 0, 0, false, errors.New("screen copy failed")
	}
	// Draw the physical Windows cursor into the captured frame so viewers can
	// distinguish it from participant collaboration cursors.
	ci := CURSORINFO{Size: uint32(unsafe.Sizeof(CURSORINFO{}))}
	if ok, _, _ := pGetCursorInfo.Call(uintptr(unsafe.Pointer(&ci))); ok != 0 && ci.Flags&CURSOR_SHOWING != 0 {
		x := int(ci.ScreenPos.X) * c.ow / maxInt(1, c.sw)
		y := int(ci.ScreenPos.Y) * c.oh / maxInt(1, c.sh)
		sz := maxInt(18, 32*c.ow/maxInt(1, c.sw))
		pDrawIconEx.Call(c.memDC, uintptr(x), uintptr(y), ci.Cursor, uintptr(sz), uintptr(sz), 0, 0, DI_NORMAL)
	}
	bmi := BITMAPINFO{BmiHeader: BITMAPINFOHEADER{BiSize: uint32(unsafe.Sizeof(BITMAPINFOHEADER{})), BiWidth: int32(c.ow), BiHeight: -int32(c.oh), BiPlanes: 1, BiBitCount: 32, BiCompression: BI_RGB}}
	r, _, _ = pGetDIBits.Call(c.memDC, c.bmp, 0, uintptr(c.oh), uintptr(unsafe.Pointer(&c.buf[0])), uintptr(unsafe.Pointer(&bmi)), DIB_RGB_COLORS)
	if r == 0 {
		return nil, 0, 0, 0, false, errors.New("GetDIBits failed")
	}
	hash := sampledFrameHash(c.buf)
	if !force && hash == previousHash {
		return nil, c.ow, c.oh, hash, false, nil
	}
	for i := 0; i < c.ow*c.oh; i++ {
		c.rgba.Pix[i*4] = c.buf[i*4+2]
		c.rgba.Pix[i*4+1] = c.buf[i*4+1]
		c.rgba.Pix[i*4+2] = c.buf[i*4]
		c.rgba.Pix[i*4+3] = 255
	}
	c.encoded.Reset()
	c.encoded.Grow(c.ow * c.oh / 3)
	if err := jpeg.Encode(&c.encoded, c.rgba, &jpeg.Options{Quality: quality}); err != nil {
		return nil, 0, 0, 0, false, err
	}
	// The frame hub owns the returned slice after CaptureJPEG returns.
	out := append([]byte(nil), c.encoded.Bytes()...)
	return out, c.ow, c.oh, hash, true, nil
}

func screenWidth() int  { r, _, _ := pGetSystemMetrics.Call(SM_CXSCREEN); return int(r) }
func screenHeight() int { r, _, _ := pGetSystemMetrics.Call(SM_CYSCREEN); return int(r) }

func routedIPv4() string {
	// Ask the Windows routing table which interface would handle a generic
	// off-link destination. GetBestInterface performs no network request; it
	// only consults local route configuration.
	destination := binary.LittleEndian.Uint32(net.IPv4(203, 0, 113, 1).To4())
	var index uint32
	result, _, _ := pGetBestInterface.Call(uintptr(destination), uintptr(unsafe.Pointer(&index)))
	if result != 0 || index == 0 {
		return ""
	}
	iface, err := net.InterfaceByIndex(int(index))
	if err != nil {
		return ""
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return ""
	}
	for _, addr := range addrs {
		var ip net.IP
		switch v := addr.(type) {
		case *net.IPNet:
			ip = v.IP
		case *net.IPAddr:
			ip = v.IP
		}
		if ip != nil && ip.To4() != nil && !ip.IsLoopback() {
			return ip.String()
		}
	}
	return ""
}

func isLikelyVirtualInterface(name string) bool {
	n := strings.ToLower(name)
	for _, part := range []string{"virtual", "vmware", "virtualbox", "vbox", "hyper-v", "host-only", "loopback", "tunnel", "vpn", "wsl", "docker"} {
		if strings.Contains(n, part) {
			return true
		}
	}
	return false
}

func networkAddresses() []NetworkAddress {
	primary := routedIPv4()
	ifaces, _ := net.Interfaces()
	items := make([]NetworkAddress, 0, 8)
	seen := map[string]bool{}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.To4() == nil || ip.IsLoopback() {
				continue
			}
			value := ip.String()
			if seen[value] {
				continue
			}
			seen[value] = true
			virtual := isLikelyVirtualInterface(iface.Name)
			isPrimary := value == primary
			description := "Active IPv4 adapter"
			if isPrimary {
				description = "Windows routed adapter (recommended)"
			} else if virtual {
				description = "Virtual or host-only adapter"
			}
			items = append(items, NetworkAddress{IP: value, Interface: iface.Name, Primary: isPrimary, Virtual: virtual, HasGateway: isPrimary, Description: description})
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Primary != items[j].Primary {
			return items[i].Primary
		}
		if items[i].Virtual != items[j].Virtual {
			return !items[i].Virtual
		}
		return items[i].Interface < items[j].Interface
	})
	return items
}

func selectLocalIPv4(preferred string, addresses []NetworkAddress) string {
	preferred = strings.TrimSpace(preferred)
	if preferred != "" {
		for _, a := range addresses {
			if a.IP == preferred {
				return preferred
			}
		}
	}
	for _, a := range addresses {
		if a.Primary {
			return a.IP
		}
	}
	for _, a := range addresses {
		if !a.Virtual {
			return a.IP
		}
	}
	if len(addresses) > 0 {
		return addresses[0].IP
	}
	return "127.0.0.1"
}

func localIPv4() string { return selectLocalIPv4("", networkAddresses()) }

func approveConnection(name, ip string, permissions PermissionSet) bool {
	title, _ := syscall.UTF16PtrFromString(appName + " — Connection request")
	capabilities := []string{"View screen", "Separate collaboration pointer"}
	if permissions.Control {
		capabilities = append(capabilities, "Mouse and keyboard control")
	}
	if permissions.Clipboard {
		capabilities = append(capabilities, "Clipboard text")
	}
	if permissions.Files {
		capabilities = append(capabilities, "File transfer")
	}
	message := fmt.Sprintf("%s (%s) wants to connect to this computer.\n\nEnabled capabilities:\n• %s\n\nThe request used a time-limited one-time PIN. Every action remains visibly logged.\n\nAllow this connection?", name, ip, strings.Join(capabilities, "\n• "))
	text, _ := syscall.UTF16PtrFromString(message)
	r, _, _ := pMessageBoxW.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), MB_YESNO|MB_ICONQUESTION|MB_SETFOREGROUND)
	return r == IDYES
}

type InputEvent struct {
	Type   string  `json:"type"`
	X      float64 `json:"x,omitempty"`
	Y      float64 `json:"y,omitempty"`
	DX     int32   `json:"dx,omitempty"`
	DY     int32   `json:"dy,omitempty"`
	Button string  `json:"button,omitempty"`
	Down   bool    `json:"down,omitempty"`
	Delta  int32   `json:"delta,omitempty"`
	Key    uint16  `json:"key,omitempty"`
	Text   string  `json:"text,omitempty"`
}

func sendInputEvents(inputs []INPUT) error {
	if len(inputs) == 0 {
		return nil
	}
	r, _, err := pSendInput.Call(uintptr(len(inputs)), uintptr(unsafe.Pointer(&inputs[0])), unsafe.Sizeof(INPUT{}))
	if int(r) != len(inputs) {
		return fmt.Errorf("SendInput accepted %d of %d events: %v", r, len(inputs), err)
	}
	return nil
}

func mouseInput(dx, dy int32, data, flags uint32) INPUT {
	in := INPUT{Type: INPUT_MOUSE}
	*(*MOUSEINPUT)(unsafe.Pointer(&in.Data[0])) = MOUSEINPUT{Dx: dx, Dy: dy, MouseData: data, DwFlags: flags}
	return in
}

func keyInput(vk uint16, flags uint32) INPUT {
	in := INPUT{Type: INPUT_KEYBOARD}
	*(*KEYBDINPUT)(unsafe.Pointer(&in.Data[0])) = KEYBDINPUT{WVk: vk, DwFlags: flags}
	return in
}

func applyInput(e InputEvent) error {
	switch e.Type {
	case "move_abs":
		x := int32(clamp01(e.X) * 65535.0)
		y := int32(clamp01(e.Y) * 65535.0)
		return sendInputEvents([]INPUT{mouseInput(x, y, 0, MOUSEEVENTF_MOVE|MOUSEEVENTF_ABSOLUTE)})
	case "move_rel":
		return sendInputEvents([]INPUT{mouseInput(e.DX, e.DY, 0, MOUSEEVENTF_MOVE)})
	case "button":
		var flag uint32
		switch e.Button {
		case "left":
			if e.Down {
				flag = MOUSEEVENTF_LEFTDOWN
			} else {
				flag = MOUSEEVENTF_LEFTUP
			}
		case "right":
			if e.Down {
				flag = MOUSEEVENTF_RIGHTDOWN
			} else {
				flag = MOUSEEVENTF_RIGHTUP
			}
		case "middle":
			if e.Down {
				flag = MOUSEEVENTF_MIDDLEDOWN
			} else {
				flag = MOUSEEVENTF_MIDDLEUP
			}
		default:
			return errors.New("unknown mouse button")
		}
		return sendInputEvents([]INPUT{mouseInput(0, 0, 0, flag)})
	case "wheel":
		return sendInputEvents([]INPUT{mouseInput(0, 0, uint32(e.Delta), MOUSEEVENTF_WHEEL)})
	case "hwheel":
		return sendInputEvents([]INPUT{mouseInput(0, 0, uint32(e.Delta), MOUSEEVENTF_HWHEEL)})
	case "key":
		flags := uint32(0)
		if !e.Down {
			flags = KEYEVENTF_KEYUP
		}
		return sendInputEvents([]INPUT{keyInput(e.Key, flags)})
	case "text":
		return sendUnicodeText(e.Text)
	default:
		return errors.New("unknown input event")
	}
}

func sendUnicodeText(text string) error {
	units := utf16.Encode([]rune(text))
	for _, u := range units {
		down := INPUT{Type: INPUT_KEYBOARD}
		up := INPUT{Type: INPUT_KEYBOARD}
		kd := KEYBDINPUT{WScan: u, DwFlags: KEYEVENTF_UNICODE}
		ku := KEYBDINPUT{WScan: u, DwFlags: KEYEVENTF_UNICODE | KEYEVENTF_KEYUP}
		*(*KEYBDINPUT)(unsafe.Pointer(&down.Data[0])) = kd
		*(*KEYBDINPUT)(unsafe.Pointer(&up.Data[0])) = ku
		inputs := [2]INPUT{down, up}
		if err := sendInputEvents(inputs[:]); err != nil {
			return err
		}
	}
	return nil
}

func setClipboardText(text string) error {
	for i := 0; i < 10; i++ {
		r, _, _ := pOpenClipboard.Call(0)
		if r != 0 {
			break
		}
		if i == 9 {
			return errors.New("clipboard is busy")
		}
		time.Sleep(20 * time.Millisecond)
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	utf := utf16.Encode([]rune(text + "\x00"))
	size := uintptr(len(utf) * 2)
	h, _, _ := pGlobalAlloc.Call(GMEM_MOVEABLE|GMEM_ZEROINIT, size)
	if h == 0 {
		return errors.New("GlobalAlloc failed")
	}
	ptr, _, _ := pGlobalLock.Call(h)
	if ptr == 0 {
		pGlobalFree.Call(h)
		return errors.New("GlobalLock failed")
	}
	if len(utf) > 0 {
		pRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&utf[0])), size)
		runtime.KeepAlive(utf)
	}
	pGlobalUnlock.Call(h)
	r, _, _ := pSetClipboardData.Call(CF_UNICODETEXT, h)
	if r == 0 {
		pGlobalFree.Call(h)
		return errors.New("SetClipboardData failed")
	}
	return nil
}

func getClipboardText() (string, error) {
	ok, _, _ := pIsClipboardFormatAvailable.Call(CF_UNICODETEXT)
	if ok == 0 {
		return "", errors.New("clipboard has no text")
	}
	for i := 0; i < 10; i++ {
		r, _, _ := pOpenClipboard.Call(0)
		if r != 0 {
			break
		}
		if i == 9 {
			return "", errors.New("clipboard is busy")
		}
		time.Sleep(20 * time.Millisecond)
	}
	defer pCloseClipboard.Call()
	h, _, _ := pGetClipboardData.Call(CF_UNICODETEXT)
	if h == 0 {
		return "", errors.New("GetClipboardData failed")
	}
	ptr, _, _ := pGlobalLock.Call(h)
	if ptr == 0 {
		return "", errors.New("GlobalLock failed")
	}
	defer pGlobalUnlock.Call(h)
	size, _, _ := pGlobalSize.Call(h)
	if size == 0 {
		return "", errors.New("GlobalSize failed")
	}
	const maxClipboardBytes = 64 << 20
	if size > maxClipboardBytes {
		return "", errors.New("clipboard text is too large")
	}
	unitCount := int(size / 2)
	if unitCount == 0 {
		return "", nil
	}
	units := make([]uint16, unitCount)
	pRtlMoveMemory.Call(uintptr(unsafe.Pointer(&units[0])), ptr, size)
	runtime.KeepAlive(units)
	n := 0
	for n < len(units) && units[n] != 0 {
		n++
	}
	return string(utf16.Decode(units[:n])), nil
}

func appDataDirectory() string {
	if v := os.Getenv("LOCALAPPDATA"); v != "" {
		return filepath.Join(v, "Texiol", "Dexk")
	}
	return filepath.Join(os.TempDir(), "Texiol", "Dexk")
}

func incomingDirectory() string {
	home, _ := os.UserHomeDir()
	if home == "" {
		return filepath.Join(appDataDirectory(), "Received Files")
	}
	return filepath.Join(home, "Downloads", "Texiol's Dexk")
}

func openAppWindow(url string) error {
	candidates := []string{
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Google", "Chrome", "Application", "chrome.exe"),
	}
	profile := filepath.Join(appDataDirectory(), "BrowserProfile")
	_ = os.MkdirAll(profile, 0755)
	for _, path := range candidates {
		if path == "" {
			continue
		}
		if _, err := os.Stat(path); err == nil {
			cmd := exec.Command(path, "--app="+url, "--start-maximized", "--user-data-dir="+profile, "--no-first-run")
			return cmd.Start()
		}
	}
	// Windows default browser fallback.
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

var (
	overlayCursorProvider func() []CursorVisual
	overlayWndProc        uintptr
	overlayKeyColor       uintptr = 0x00010101
	overlayCacheMu        sync.RWMutex
	overlayCache          []CursorVisual
	overlaySignature      string
)

func startCursorOverlay(provider func() []CursorVisual) {
	overlayCursorProvider = provider
	go runCursorOverlay()
}

func runCursorOverlay() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	instance, _, _ := pGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("TexiolDexkCursorOverlayV2")
	overlayWndProc = syscall.NewCallback(cursorOverlayProc)
	bg, _, _ := pCreateSolidBrush.Call(overlayKeyColor)
	wc := WNDCLASSEXW{
		Size:       uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		Style:      0x0001 | 0x0002,
		WndProc:    overlayWndProc,
		Instance:   instance,
		Background: bg,
		ClassName:  className,
	}
	atom, _, _ := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return
	}
	hwnd, _, _ := pCreateWindowExW.Call(
		WS_EX_LAYERED|WS_EX_TRANSPARENT|WS_EX_TOPMOST|WS_EX_TOOLWINDOW|WS_EX_NOACTIVATE,
		uintptr(unsafe.Pointer(className)), 0, WS_POPUP,
		0, 0, uintptr(screenWidth()), uintptr(screenHeight()),
		0, 0, instance, 0,
	)
	if hwnd == 0 {
		return
	}
	pSetLayeredWindowAttributes.Call(hwnd, overlayKeyColor, 255, LWA_COLORKEY)
	// Keep collaboration pointers out of the captured desktop. Without this,
	// CAPTUREBLT/layered-window capture can recursively capture the overlay and
	// make the pointer appear to blink or duplicate in the remote viewer.
	pSetWindowDisplayAffinity.Call(hwnd, WDA_EXCLUDEFROMCAPTURE)
	pSetWindowPos.Call(hwnd, ^uintptr(0), 0, 0, uintptr(screenWidth()), uintptr(screenHeight()), 0x0010|0x0040|0x0001|0x0002)
	pShowWindow.Call(hwnd, SW_SHOWNOACTIVATE)
	pSetTimer.Call(hwnd, 1, 33, 0)
	var msg MSG
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func cursorVisualSignature(items []CursorVisual) string {
	var b strings.Builder
	for _, c := range items {
		fmt.Fprintf(&b, "%s|%s|%.5f|%.5f|%t|%d;", c.ID, c.Mode, c.X, c.Y, c.Visible, c.Pulse)
	}
	return b.String()
}

func overlayNeedsAnimation(items []CursorVisual) bool {
	now := time.Now().UnixMilli()
	for _, c := range items {
		if c.Pulse > 0 && now-c.Pulse >= 0 && now-c.Pulse < 480 {
			return true
		}
	}
	return false
}

func cursorOverlayProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_NCHITTEST:
		return ^uintptr(0)
	case WM_ERASEBKGND:
		return 1
	case WM_TIMER:
		if overlayCursorProvider != nil {
			items := overlayCursorProvider()
			sig := cursorVisualSignature(items)
			overlayCacheMu.Lock()
			changed := sig != overlaySignature
			if changed {
				overlaySignature = sig
				overlayCache = append(overlayCache[:0], items...)
			}
			animate := overlayNeedsAnimation(items)
			overlayCacheMu.Unlock()
			if changed || animate {
				pInvalidateRect.Call(hwnd, 0, 0)
			}
		}
		return 0
	case WM_PAINT:
		var ps PAINTSTRUCT
		hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		if hdc != 0 {
			var rect RECT
			pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rect)))
			bg, _, _ := pCreateSolidBrush.Call(overlayKeyColor)
			pFillRect.Call(hdc, uintptr(unsafe.Pointer(&rect)), bg)
			pDeleteObject.Call(bg)
			pSetBkMode.Call(hdc, TRANSPARENT_BK)
			overlayCacheMu.RLock()
			items := append([]CursorVisual(nil), overlayCache...)
			overlayCacheMu.RUnlock()
			for _, c := range items {
				if c.Visible {
					drawOverlayCursor(hdc, c)
				}
			}
		}
		pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func drawOverlayCursor(hdc uintptr, c CursorVisual) {
	x := int32(clamp01(c.X) * float64(maxInt(1, screenWidth()-1)))
	y := int32(clamp01(c.Y) * float64(maxInt(1, screenHeight()-1)))
	if c.SharedSystemCursor {
		var point POINT
		if ok, _, _ := pGetCursorPos.Call(uintptr(unsafe.Pointer(&point))); ok != 0 {
			x, y = point.X, point.Y
		}
	}
	color := colorRef(c.Color)
	pen, _, _ := pCreatePen.Call(PS_SOLID, 2, color)
	brush, _, _ := pCreateSolidBrush.Call(color)
	oldPen, _, _ := pSelectObject.Call(hdc, pen)
	oldBrush, _, _ := pSelectObject.Call(hdc, brush)
	if c.SharedSystemCursor {
		// Windows exposes one real system cursor. In Control mode we draw only a
		// participant halo and label around that shared cursor, not a second arrow.
		// Independent coloured arrows are reserved for Pointer mode.
		pEllipse.Call(hdc, uintptr(x-13), uintptr(y-13), uintptr(x+13), uintptr(y+13))
	} else {
		pts := []POINT{{x, y}, {x + 2, y + 23}, {x + 8, y + 17}, {x + 13, y + 29}, {x + 19, y + 26}, {x + 13, y + 14}, {x + 23, y + 13}}
		pPolygon.Call(hdc, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)))
	}
	if c.Pulse > 0 {
		age := time.Now().UnixMilli() - c.Pulse
		if age >= 0 && age < 480 {
			r := int32(14 + age/25)
			pEllipse.Call(hdc, uintptr(x-r), uintptr(y-r), uintptr(x+r), uintptr(y+r))
		}
	}
	pSetTextColor.Call(hdc, color)
	label := c.Label
	if len([]rune(label)) > 22 {
		label = string([]rune(label)[:22])
	}
	if c.SharedSystemCursor {
		label += " · controlling"
	} else {
		label += " · guide pointer"
	}
	wide, _ := syscall.UTF16FromString(label)
	pTextOutW.Call(hdc, uintptr(x+18), uintptr(y+24), uintptr(unsafe.Pointer(&wide[0])), uintptr(len(wide)-1))
	pSelectObject.Call(hdc, oldPen)
	pSelectObject.Call(hdc, oldBrush)
	pDeleteObject.Call(pen)
	pDeleteObject.Call(brush)
}

func colorRef(hex string) uintptr {
	var r, g, b uint64 = 108, 124, 255
	if len(hex) == 7 && hex[0] == '#' {
		if v, err := strconv.ParseUint(hex[1:], 16, 32); err == nil {
			r = (v >> 16) & 0xff
			g = (v >> 8) & 0xff
			b = v & 0xff
		}
	}
	return uintptr(r | (g << 8) | (b << 16))
}

func openFolder(path string) error {
	return exec.Command("explorer.exe", path).Start()
}
