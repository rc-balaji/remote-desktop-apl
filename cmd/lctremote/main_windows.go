//go:build windows

package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	appName             = "LCT Remote Assist"
	appVersion          = "0.4.0 Resilient"
	defaultPort         = 45900
	maxFrameWidth       = 1920
	maxFileSize         = 250 * 1024 * 1024
	viewerToolbarHeight = 72
)

const (
	WM_CREATE         = 0x0001
	WM_DESTROY        = 0x0002
	WM_SIZE           = 0x0005
	WM_PAINT          = 0x000F
	WM_CLOSE          = 0x0010
	WM_ERASEBKGND     = 0x0014
	WM_SETCURSOR      = 0x0020
	WM_TIMER          = 0x0113
	WM_COMMAND        = 0x0111
	WM_CTLCOLORSTATIC = 0x0138
	WM_CTLCOLOREDIT   = 0x0133
	WM_KEYDOWN        = 0x0100
	WM_KEYUP          = 0x0101
	WM_SYSKEYDOWN     = 0x0104
	WM_SYSKEYUP       = 0x0105
	WM_MOUSEMOVE      = 0x0200
	WM_LBUTTONDOWN    = 0x0201
	WM_LBUTTONUP      = 0x0202
	WM_RBUTTONDOWN    = 0x0204
	WM_RBUTTONUP      = 0x0205
	WM_MBUTTONDOWN    = 0x0207
	WM_MBUTTONUP      = 0x0208
	WM_MOUSEWHEEL     = 0x020A
	WM_APP            = 0x8000
	WM_APP_LOG        = WM_APP + 1
	WM_APP_INCOMING   = WM_APP + 2
	WM_APP_SHOWVIEW   = WM_APP + 3
	WM_APP_NEWFRAME   = WM_APP + 4
	WM_APP_FILEASK    = WM_APP + 5
	WM_APP_STATUS     = WM_APP + 6
	WM_APP_APPROVAL   = WM_APP + 7
	WM_DPICHANGED     = 0x02E0
)

const (
	WS_OVERLAPPED          = 0x00000000
	WS_CAPTION             = 0x00C00000
	WS_SYSMENU             = 0x00080000
	WS_THICKFRAME          = 0x00040000
	WS_MINIMIZEBOX         = 0x00020000
	WS_MAXIMIZEBOX         = 0x00010000
	WS_OVERLAPPEDWINDOW    = WS_OVERLAPPED | WS_CAPTION | WS_SYSMENU | WS_THICKFRAME | WS_MINIMIZEBOX | WS_MAXIMIZEBOX
	WS_VISIBLE             = 0x10000000
	WS_CHILD               = 0x40000000
	WS_POPUP               = 0x80000000
	WS_BORDER              = 0x00800000
	WS_TABSTOP             = 0x00010000
	WS_VSCROLL             = 0x00200000
	ES_LEFT                = 0x0000
	ES_AUTOHSCROLL         = 0x0080
	ES_MULTILINE           = 0x0004
	ES_AUTOVSCROLL         = 0x0040
	ES_READONLY            = 0x0800
	ES_PASSWORD            = 0x0020
	BS_PUSHBUTTON          = 0x00000000
	BS_AUTOCHECKBOX        = 0x00000003
	SS_LEFT                = 0x00000000
	CW_USEDEFAULT          = int32(-2147483648)
	SW_HIDE                = 0
	SW_SHOW                = 5
	COLOR_WINDOW           = 5
	IDC_ARROW              = 32512
	IDI_APPLICATION        = 32512
	MB_OK                  = 0x00000000
	MB_YESNO               = 0x00000004
	MB_ICONINFORMATION     = 0x00000040
	MB_ICONWARNING         = 0x00000030
	MB_ICONQUESTION        = 0x00000020
	IDYES                  = 6
	BM_GETCHECK            = 0x00F0
	BM_SETCHECK            = 0x00F1
	BST_CHECKED            = 1
	EM_SETSEL              = 0x00B1
	EM_REPLACESEL          = 0x00C2
	EM_SETCUEBANNER        = 0x1501
	WM_SETFONT             = 0x0030
	DEFAULT_GUI_FONT       = 17
	SRCCOPY                = 0x00CC0020
	DIB_RGB_COLORS         = 0
	BI_RGB                 = 0
	SM_CXSCREEN            = 0
	SM_CYSCREEN            = 1
	MOUSEEVENTF_MOVE       = 0x0001
	MOUSEEVENTF_LEFTDOWN   = 0x0002
	MOUSEEVENTF_LEFTUP     = 0x0004
	MOUSEEVENTF_RIGHTDOWN  = 0x0008
	MOUSEEVENTF_RIGHTUP    = 0x0010
	MOUSEEVENTF_MIDDLEDOWN = 0x0020
	MOUSEEVENTF_MIDDLEUP   = 0x0040
	MOUSEEVENTF_WHEEL      = 0x0800
	KEYEVENTF_KEYUP        = 0x0002
	OFN_FILEMUSTEXIST      = 0x00001000
	OFN_PATHMUSTEXIST      = 0x00000800
	OFN_EXPLORER           = 0x00080000
	CF_UNICODETEXT         = 13
	WS_EX_TOPMOST          = 0x00000008
	WS_EX_TOOLWINDOW       = 0x00000080
	WS_EX_LAYERED          = 0x00080000
	WS_EX_TRANSPARENT      = 0x00000020
	WS_EX_NOACTIVATE       = 0x08000000
	LWA_COLORKEY           = 0x00000001
	HWND_TOPMOST           = ^uintptr(0)
	SWP_NOSIZE             = 0x0001
	SWP_NOACTIVATE         = 0x0010
	SWP_SHOWWINDOW         = 0x0040
	TRANSPARENT            = 1
	OPAQUE                 = 2
	PS_SOLID               = 0
	DT_LEFT                = 0x00000000
	DT_CENTER              = 0x00000001
	DT_RIGHT               = 0x00000002
	DT_VCENTER             = 0x00000004
	DT_SINGLELINE          = 0x00000020
	DT_END_ELLIPSIS        = 0x00008000
	FW_NORMAL              = 400
	FW_SEMIBOLD            = 600
	FW_BOLD                = 700
	DEFAULT_CHARSET        = 1
	OUT_DEFAULT_PRECIS     = 0
	CLIP_DEFAULT_PRECIS    = 0
	CLEARTYPE_QUALITY      = 5
	DEFAULT_PITCH          = 0
	FF_DONTCARE            = 0
	GMEM_MOVEABLE          = 0x0002
	GMEM_ZEROINIT          = 0x0040
)

const (
	IDC_START_HOST      = 1001
	IDC_STOP_HOST       = 1002
	IDC_REMOTE          = 1003
	IDC_PIN             = 1004
	IDC_CONNECT         = 1005
	IDC_ALLOW_CTRL      = 1006
	IDC_ALLOW_CLIP      = 1007
	IDC_ALLOW_FILE      = 1008
	IDC_SEND_CLIP       = 1009
	IDC_GET_CLIP        = 1010
	IDC_SEND_FILE       = 1011
	IDC_DISCONNECT      = 1012
	IDC_LOG             = 1013
	IDC_POINTER_MODE    = 1101
	IDC_CONTROL_MODE    = 1102
	IDC_VIEW_CLIP       = 1103
	IDC_VIEW_FILE       = 1104
	IDC_VIEW_DISCONNECT = 1105
	IDC_NAV_HOME        = 1201
	IDC_NAV_SESSIONS    = 1202
	IDC_NAV_PERMISSIONS = 1203
	IDC_NAV_ABOUT       = 1204
	IDC_COPY_ADDRESS    = 1205
	IDC_COPY_PIN        = 1206
	IDC_COPY_DEVICE     = 1207
)

type WNDCLASSEX struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     syscall.Handle
	HIcon         syscall.Handle
	HCursor       syscall.Handle
	HbrBackground syscall.Handle
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       syscall.Handle
}

type MSG struct {
	HWnd    syscall.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

type POINT struct{ X, Y int32 }
type RECT struct{ Left, Top, Right, Bottom int32 }
type PAINTSTRUCT struct {
	Hdc         syscall.Handle
	FErase      int32
	RcPaint     RECT
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}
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
type RGBQUAD struct{ Blue, Green, Red, Reserved byte }
type BITMAPINFO struct {
	BmiHeader BITMAPINFOHEADER
	BmiColors [1]RGBQUAD
}
type OPENFILENAME struct {
	LStructSize       uint32
	HwndOwner         syscall.Handle
	HInstance         syscall.Handle
	LpstrFilter       *uint16
	LpstrCustomFilter *uint16
	NMaxCustFilter    uint32
	NFilterIndex      uint32
	LpstrFile         *uint16
	NMaxFile          uint32
	LpstrFileTitle    *uint16
	NMaxFileTitle     uint32
	LpstrInitialDir   *uint16
	LpstrTitle        *uint16
	Flags             uint32
	NFileOffset       uint16
	NFileExtension    uint16
	LpstrDefExt       *uint16
	LCustData         uintptr
	LpfnHook          uintptr
	LpTemplateName    *uint16
}

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")

	pRegisterClassExW              = user32.NewProc("RegisterClassExW")
	pCreateWindowExW               = user32.NewProc("CreateWindowExW")
	pDefWindowProcW                = user32.NewProc("DefWindowProcW")
	pShowWindow                    = user32.NewProc("ShowWindow")
	pUpdateWindow                  = user32.NewProc("UpdateWindow")
	pGetMessageW                   = user32.NewProc("GetMessageW")
	pTranslateMessage              = user32.NewProc("TranslateMessage")
	pDispatchMessageW              = user32.NewProc("DispatchMessageW")
	pPostQuitMessage               = user32.NewProc("PostQuitMessage")
	pLoadCursorW                   = user32.NewProc("LoadCursorW")
	pLoadIconW                     = user32.NewProc("LoadIconW")
	pMessageBoxW                   = user32.NewProc("MessageBoxW")
	pSetWindowTextW                = user32.NewProc("SetWindowTextW")
	pGetWindowTextW                = user32.NewProc("GetWindowTextW")
	pGetWindowTextLengthW          = user32.NewProc("GetWindowTextLengthW")
	pSendMessageW                  = user32.NewProc("SendMessageW")
	pPostMessageW                  = user32.NewProc("PostMessageW")
	pDestroyWindow                 = user32.NewProc("DestroyWindow")
	pInvalidateRect                = user32.NewProc("InvalidateRect")
	pBeginPaint                    = user32.NewProc("BeginPaint")
	pEndPaint                      = user32.NewProc("EndPaint")
	pGetClientRect                 = user32.NewProc("GetClientRect")
	pGetDC                         = user32.NewProc("GetDC")
	pReleaseDC                     = user32.NewProc("ReleaseDC")
	pGetSystemMetrics              = user32.NewProc("GetSystemMetrics")
	pSetCursorPos                  = user32.NewProc("SetCursorPos")
	pMouseEvent                    = user32.NewProc("mouse_event")
	pKeybdEvent                    = user32.NewProc("keybd_event")
	pOpenClipboard                 = user32.NewProc("OpenClipboard")
	pCloseClipboard                = user32.NewProc("CloseClipboard")
	pEmptyClipboard                = user32.NewProc("EmptyClipboard")
	pGetClipboardData              = user32.NewProc("GetClipboardData")
	pSetClipboardData              = user32.NewProc("SetClipboardData")
	pSetLayeredWindowAttributes    = user32.NewProc("SetLayeredWindowAttributes")
	pSetWindowPos                  = user32.NewProc("SetWindowPos")
	pMoveWindow                    = user32.NewProc("MoveWindow")
	pGetCursorPos                  = user32.NewProc("GetCursorPos")
	pSetTimer                      = user32.NewProc("SetTimer")
	pKillTimer                     = user32.NewProc("KillTimer")
	pSetFocus                      = user32.NewProc("SetFocus")
	pSetProcessDPIAware            = user32.NewProc("SetProcessDPIAware")
	pSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")

	pGetStockObject         = gdi32.NewProc("GetStockObject")
	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pGetDIBits              = gdi32.NewProc("GetDIBits")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pStretchDIBits          = gdi32.NewProc("StretchDIBits")
	pStretchBlt             = gdi32.NewProc("StretchBlt")
	pSetStretchBltMode      = gdi32.NewProc("SetStretchBltMode")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pCreatePen              = gdi32.NewProc("CreatePen")
	pRoundRect              = gdi32.NewProc("RoundRect")
	pRectangle              = gdi32.NewProc("Rectangle")
	pEllipse                = gdi32.NewProc("Ellipse")
	pPolygon                = gdi32.NewProc("Polygon")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pSetBkColor             = gdi32.NewProc("SetBkColor")
	pDrawTextW              = user32.NewProc("DrawTextW")
	pCreateFontW            = gdi32.NewProc("CreateFontW")
	pFillRect               = user32.NewProc("FillRect")
	pMoveToEx               = gdi32.NewProc("MoveToEx")
	pLineTo                 = gdi32.NewProc("LineTo")

	pGlobalAlloc  = kernel32.NewProc("GlobalAlloc")
	pGlobalLock   = kernel32.NewProc("GlobalLock")
	pGlobalUnlock = kernel32.NewProc("GlobalUnlock")
	pGlobalFree   = kernel32.NewProc("GlobalFree")

	pGetOpenFileNameW = comdlg32.NewProc("GetOpenFileNameW")
)

var (
	hInst               syscall.Handle
	hwndMain            syscall.Handle
	hwndLog             syscall.Handle
	hwndRemoteEdit      syscall.Handle
	hwndPinEdit         syscall.Handle
	hwndHostAddressEdit syscall.Handle
	hwndHostPINEdit     syscall.Handle
	hwndDeviceIDEdit    syscall.Handle
	hwndAddrLabel       syscall.Handle
	hwndPinLabel        syscall.Handle
	hwndStatusLabel     syscall.Handle
	hwndAllowCtrl       syscall.Handle
	hwndAllowClip       syscall.Handle
	hwndAllowFile       syscall.Handle
	hwndViewer          syscall.Handle
	hwndPointerOverlay  syscall.Handle

	mainClass    = "LCTRemoteAssistMain"
	viewClass    = "LCTRemoteAssistViewer"
	overlayClass = "LCTRemoteAssistPointerOverlay"

	listenerMu      sync.Mutex
	listener        net.Listener
	hostPIN         string
	activeSessionMu sync.Mutex
	activeSession   *Session

	logMu         sync.Mutex
	logQueue      []string
	incomingMu    sync.Mutex
	incomingQueue []*incomingRequest
	approvalMu    sync.Mutex
	approvalQueue []*approvalRequest
	fileAskMu     sync.Mutex
	fileAskQueue  []*fileAskRequest
	viewerMu      sync.Mutex
	viewerPending *Session
	statusMu      sync.Mutex
	statusQueue   []string

	viewerFrameMu        sync.RWMutex
	viewerFrameBGRA      []byte
	viewerFrameW         int
	viewerFrameH         int
	viewerHostW          int
	viewerHostH          int
	viewerCompressedCh   = make(chan compressedFrame, 1)
	viewerRepaintPending atomic.Bool

	viewerBackDC     syscall.Handle
	viewerBackBitmap syscall.Handle
	viewerBackOld    syscall.Handle
	viewerBackW      int
	viewerBackH      int

	viewerControlMode       atomic.Bool
	viewerHostCursorMu      sync.RWMutex
	viewerHostCursorX       int
	viewerHostCursorY       int
	viewerHostCursorVisible bool
	viewerFPS               atomic.Int64
	viewerLatencyMS         atomic.Int64
	frameCounter            atomic.Int64
	frameWindowStart        = time.Now()

	remotePointerMu          sync.RWMutex
	remotePointerX           int
	remotePointerY           int
	remotePointerVisible     bool
	remotePointerPulseUntil  time.Time
	remotePointerPostPending atomic.Bool

	uiStateMu             sync.RWMutex
	deviceIDText          = "—"
	hostAddressText       = "Not receiving"
	hostPINText           = "—"
	statusText            = "Idle"
	allowControlSetting   = true
	allowClipboardSetting = true
	allowFilesSetting     = true
	activityHistory       []string
	mainHoverID           int
	mainPressedID         int
	mainPage              = IDC_NAV_HOME
	viewerHoverID         int
	viewerPressedID       int
	mainHitRects          = map[int]RECT{}
	viewerHitRects        = map[int]RECT{}

	fontTitle   syscall.Handle
	fontHeading syscall.Handle
	fontBody    syscall.Handle
	fontSmall   syscall.Handle
	fontMono    syscall.Handle
	brushEdit   syscall.Handle
)

type incomingRequest struct {
	conn   net.Conn
	result chan bool
}
type approvalRequest struct {
	title  string
	text   string
	peer   string
	result chan bool
}
type compressedFrame struct {
	data []byte
	w, h int
}
type fileAskRequest struct {
	name   string
	size   int64
	result chan bool
}

type Config struct {
	DeviceID string `json:"device_id"`
}

func main() {
	enableDPIAwareness()
	r, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	hInst = syscall.Handle(r)
	initUIResources()
	registerClasses()
	createMainWindow()
	createPointerOverlay()
	go viewerDecodeLoop()
	uiLog("Started " + appName + " " + appVersion)
	uiLog("Security: each incoming session requires a one-time PIN and visible approval.")
	uiLog("Direct mode works on LAN or via a reachable public IP/port-forward. Numeric-ID relay is not included in this MVP.")
	messageLoop()
}

func enableDPIAwareness() {
	// Per-monitor V2 awareness prevents Windows from bitmap-scaling the whole UI.
	// -4 is DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2.
	if r, _, _ := pSetProcessDpiAwarenessContext.Call(^uintptr(3)); r == 0 {
		pSetProcessDPIAware.Call()
	}
}

func rgb(r, g, b byte) uintptr {
	return uintptr(uint32(r) | uint32(g)<<8 | uint32(b)<<16)
}

func initUIResources() {
	fontTitle = createUIFont(-27, FW_BOLD, "Segoe UI")
	fontHeading = createUIFont(-19, FW_SEMIBOLD, "Segoe UI")
	fontBody = createUIFont(-15, FW_NORMAL, "Segoe UI")
	fontSmall = createUIFont(-13, FW_NORMAL, "Segoe UI")
	fontMono = createUIFont(-20, FW_SEMIBOLD, "Consolas")
	b, _, _ := pCreateSolidBrush.Call(rgb(255, 255, 255))
	brushEdit = syscall.Handle(b)
}

func createUIFont(height int32, weight int, face string) syscall.Handle {
	r, _, _ := pCreateFontW.Call(
		uintptr(height), 0, 0, 0, uintptr(weight),
		0, 0, 0, DEFAULT_CHARSET, OUT_DEFAULT_PRECIS,
		CLIP_DEFAULT_PRECIS, CLEARTYPE_QUALITY,
		DEFAULT_PITCH|FF_DONTCARE,
		uintptr(unsafe.Pointer(utf16(face))),
	)
	return syscall.Handle(r)
}

func createPointerOverlay() {
	ex := uint32(WS_EX_LAYERED | WS_EX_TRANSPARENT | WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE)
	hwndPointerOverlay = createWindow(ex, overlayClass, "", WS_POPUP, 0, 0, 94, 64, 0, 0)
	if hwndPointerOverlay == 0 {
		uiLog("Remote pointer overlay could not be created")
		return
	}
	pSetLayeredWindowAttributes.Call(uintptr(hwndPointerOverlay), rgb(0, 0, 0), 255, LWA_COLORKEY)
	pShowWindow.Call(uintptr(hwndPointerOverlay), SW_HIDE)
}

func overlayWndProc(hwnd syscall.Handle, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		paintPointerOverlay(hwnd)
		return 0
	case WM_APP_NEWFRAME:
		remotePointerPostPending.Store(false)
		remotePointerMu.RLock()
		x, y := remotePointerX, remotePointerY
		pulse := time.Now().Before(remotePointerPulseUntil)
		visible := remotePointerVisible
		remotePointerMu.RUnlock()
		if visible {
			pSetWindowPos.Call(uintptr(hwnd), HWND_TOPMOST, uintptr(x-7), uintptr(y-7), 94, 64, SWP_NOACTIVATE|SWP_SHOWWINDOW)
			pInvalidateRect.Call(uintptr(hwnd), 0, 0)
			if pulse {
				pSetTimer.Call(uintptr(hwnd), 1, 50, 0)
			}
		}
		return 0
	case WM_TIMER:
		remotePointerMu.RLock()
		active := time.Now().Before(remotePointerPulseUntil)
		remotePointerMu.RUnlock()
		pInvalidateRect.Call(uintptr(hwnd), 0, 0)
		if !active {
			pKillTimer.Call(uintptr(hwnd), 1)
		}
		return 0
	case WM_DESTROY:
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return r
}

func paintPointerOverlay(hwnd syscall.Handle) {
	var ps PAINTSTRUCT
	hdc, _, _ := pBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
	defer pEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))

	var rc RECT
	pGetClientRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))
	bg, _, _ := pCreateSolidBrush.Call(rgb(0, 0, 0))
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), bg)
	pDeleteObject.Call(bg)

	// A distinct collaboration pointer, intentionally different from Windows' system cursor.
	brush, _, _ := pCreateSolidBrush.Call(rgb(67, 214, 255))
	pen, _, _ := pCreatePen.Call(PS_SOLID, 2, rgb(7, 25, 45))
	oldBrush, _, _ := pSelectObject.Call(hdc, brush)
	oldPen, _, _ := pSelectObject.Call(hdc, pen)
	pts := []POINT{{6, 5}, {7, 35}, {15, 27}, {22, 43}, {29, 40}, {22, 24}, {34, 23}}
	pPolygon.Call(hdc, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)))
	pSelectObject.Call(hdc, oldBrush)
	pSelectObject.Call(hdc, oldPen)
	pDeleteObject.Call(brush)
	pDeleteObject.Call(pen)

	remotePointerMu.RLock()
	pulse := time.Now().Before(remotePointerPulseUntil)
	remotePointerMu.RUnlock()
	if pulse {
		ringPen, _, _ := pCreatePen.Call(PS_SOLID, 3, rgb(255, 116, 186))
		nullBrush, _, _ := pGetStockObject.Call(5) // NULL_BRUSH
		op, _, _ := pSelectObject.Call(hdc, ringPen)
		ob, _, _ := pSelectObject.Call(hdc, nullBrush)
		pEllipse.Call(hdc, 1, 1, 48, 48)
		pSelectObject.Call(hdc, op)
		pSelectObject.Call(hdc, ob)
		pDeleteObject.Call(ringPen)
	}

	drawText(hdc, "Remote", RECT{38, 6, 92, 28}, fontSmall, rgb(229, 245, 255), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
}

func updateRemotePointer(x, y int, pulse bool) {
	if hwndPointerOverlay == 0 {
		return
	}
	remotePointerMu.Lock()
	remotePointerX = x
	remotePointerY = y
	remotePointerVisible = true
	if pulse {
		remotePointerPulseUntil = time.Now().Add(350 * time.Millisecond)
	}
	remotePointerMu.Unlock()
	if remotePointerPostPending.CompareAndSwap(false, true) {
		pPostMessageW.Call(uintptr(hwndPointerOverlay), WM_APP_NEWFRAME, 0, 0)
	}
}

func hideRemotePointer() {
	remotePointerMu.Lock()
	remotePointerVisible = false
	remotePointerMu.Unlock()
	if hwndPointerOverlay != 0 {
		pShowWindow.Call(uintptr(hwndPointerOverlay), SW_HIDE)
	}
}

func drawText(hdc uintptr, text string, rc RECT, font syscall.Handle, color uintptr, flags uintptr) {
	old, _, _ := pSelectObject.Call(hdc, uintptr(font))
	pSetBkMode.Call(hdc, TRANSPARENT)
	pSetTextColor.Call(hdc, color)
	t := syscall.StringToUTF16(text)
	if len(t) > 0 {
		pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&t[0])), uintptr(len(t)-1), uintptr(unsafe.Pointer(&rc)), flags)
	}
	pSelectObject.Call(hdc, old)
}

func fillRectColor(hdc uintptr, rc RECT, color uintptr) {
	b, _, _ := pCreateSolidBrush.Call(color)
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), b)
	pDeleteObject.Call(b)
}

func roundRectColor(hdc uintptr, rc RECT, radius int32, fill, border uintptr) {
	brush, _, _ := pCreateSolidBrush.Call(fill)
	pen, _, _ := pCreatePen.Call(PS_SOLID, 1, border)
	oldBrush, _, _ := pSelectObject.Call(hdc, brush)
	oldPen, _, _ := pSelectObject.Call(hdc, pen)
	pRoundRect.Call(hdc, uintptr(rc.Left), uintptr(rc.Top), uintptr(rc.Right), uintptr(rc.Bottom), uintptr(radius), uintptr(radius))
	pSelectObject.Call(hdc, oldBrush)
	pSelectObject.Call(hdc, oldPen)
	pDeleteObject.Call(brush)
	pDeleteObject.Call(pen)
}

func rectContains(rc RECT, x, y int) bool {
	return int32(x) >= rc.Left && int32(x) < rc.Right && int32(y) >= rc.Top && int32(y) < rc.Bottom
}

func pointFromLParam(lParam uintptr) (int, int) {
	return int(int16(lParam & 0xffff)), int(int16((lParam >> 16) & 0xffff))
}

func drawToolbarButton(hdc uintptr, id int, label string, rc RECT, selected, enabled bool) {
	viewerHitRects[id] = rc
	hovered := viewerHoverID == id
	pressed := viewerPressedID == id
	fill := rgb(26, 33, 50)
	border := rgb(53, 64, 88)
	text := rgb(211, 221, 239)
	if selected {
		fill = rgb(39, 83, 124)
		border = rgb(74, 204, 255)
		text = rgb(239, 252, 255)
	} else if hovered {
		fill = rgb(34, 43, 64)
		border = rgb(75, 88, 116)
	}
	if pressed {
		fill = rgb(24, 65, 101)
	}
	if !enabled {
		fill = rgb(20, 25, 37)
		border = rgb(39, 46, 63)
		text = rgb(101, 112, 133)
	}
	roundRectColor(hdc, rc, 14, fill, border)
	drawText(hdc, label, rc, fontSmall, text, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
}

func drawHostCursor(hdc uintptr, x, y int) {
	shadowBrush, _, _ := pCreateSolidBrush.Call(rgb(4, 9, 18))
	shadowPen, _, _ := pCreatePen.Call(PS_SOLID, 1, rgb(4, 9, 18))
	ob, _, _ := pSelectObject.Call(hdc, shadowBrush)
	op, _, _ := pSelectObject.Call(hdc, shadowPen)
	shadow := []POINT{{int32(x + 2), int32(y + 2)}, {int32(x + 3), int32(y + 28)}, {int32(x + 10), int32(y + 21)}, {int32(x + 16), int32(y + 35)}, {int32(x + 22), int32(y + 32)}, {int32(x + 16), int32(y + 18)}, {int32(x + 28), int32(y + 18)}}
	pPolygon.Call(hdc, uintptr(unsafe.Pointer(&shadow[0])), uintptr(len(shadow)))
	pSelectObject.Call(hdc, ob)
	pSelectObject.Call(hdc, op)
	pDeleteObject.Call(shadowBrush)
	pDeleteObject.Call(shadowPen)

	brush, _, _ := pCreateSolidBrush.Call(rgb(255, 255, 255))
	pen, _, _ := pCreatePen.Call(PS_SOLID, 2, rgb(44, 111, 255))
	ob, _, _ = pSelectObject.Call(hdc, brush)
	op, _, _ = pSelectObject.Call(hdc, pen)
	pts := []POINT{{int32(x), int32(y)}, {int32(x + 1), int32(y + 26)}, {int32(x + 8), int32(y + 19)}, {int32(x + 14), int32(y + 33)}, {int32(x + 20), int32(y + 30)}, {int32(x + 14), int32(y + 16)}, {int32(x + 26), int32(y + 16)}}
	pPolygon.Call(hdc, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)))
	pSelectObject.Call(hdc, ob)
	pSelectObject.Call(hdc, op)
	pDeleteObject.Call(brush)
	pDeleteObject.Call(pen)

	label := RECT{int32(x + 26), int32(y + 2), int32(x + 74), int32(y + 24)}
	roundRectColor(hdc, label, 10, rgb(22, 32, 52), rgb(78, 136, 255))
	drawText(hdc, "Host", label, fontSmall, rgb(235, 244, 255), DT_CENTER|DT_VCENTER|DT_SINGLELINE)
}

func viewerHitTest(x, y int) int {
	for id, rc := range viewerHitRects {
		if rectContains(rc, x, y) {
			return id
		}
	}
	return 0
}

func handleViewerAction(id int) {
	s := getActiveSession()
	switch id {
	case IDC_POINTER_MODE:
		viewerControlMode.Store(false)
		uiLog("Viewer mode changed to collaboration pointer")
	case IDC_CONTROL_MODE:
		if s != nil && s.allowControl {
			viewerControlMode.Store(true)
			uiLog("Viewer mode changed to remote control")
		}
	case IDC_VIEW_CLIP:
		go sendClipboardToRemote()
	case IDC_VIEW_FILE:
		sendFileToRemote()
	case IDC_VIEW_DISCONNECT:
		go disconnectActive("Disconnected from viewer toolbar")
	}
	if hwndViewer != 0 {
		pInvalidateRect.Call(uintptr(hwndViewer), 0, 0)
	}
}

func registerClasses() {
	cursor, _, _ := pLoadCursorW.Call(0, uintptr(IDC_ARROW))
	icon, _, _ := pLoadIconW.Call(0, uintptr(IDI_APPLICATION))
	mainName := utf16(mainClass)
	wc := WNDCLASSEX{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEX{})),
		LpfnWndProc:   syscall.NewCallback(mainWndProc),
		HInstance:     hInst,
		HIcon:         syscall.Handle(icon),
		HCursor:       syscall.Handle(cursor),
		HbrBackground: syscall.Handle(COLOR_WINDOW + 1),
		LpszClassName: mainName,
		HIconSm:       syscall.Handle(icon),
	}
	if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		panic(fmt.Sprintf("register main window class: %v", err))
	}
	viewName := utf16(viewClass)
	vw := wc
	vw.LpszClassName = viewName
	vw.LpfnWndProc = syscall.NewCallback(viewWndProc)
	if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&vw))); r == 0 {
		panic(fmt.Sprintf("register viewer window class: %v", err))
	}
	overlayName := utf16(overlayClass)
	ow := wc
	ow.LpszClassName = overlayName
	ow.LpfnWndProc = syscall.NewCallback(overlayWndProc)
	ow.HbrBackground = 0
	if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&ow))); r == 0 {
		panic(fmt.Sprintf("register pointer overlay class: %v", err))
	}
}

func createMainWindow() {
	hwndMain = createWindow(0, mainClass, appName+" — "+appVersion, WS_OVERLAPPEDWINDOW|WS_VISIBLE,
		CW_USEDEFAULT, CW_USEDEFAULT, 1120, 760, 0, 0)
	if hwndMain == 0 {
		panic("failed to create main window")
	}
	createMainControls()
	pShowWindow.Call(uintptr(hwndMain), SW_SHOW)
	pUpdateWindow.Call(uintptr(hwndMain))
}

func createMainControls() {
	cfg := loadConfig()
	uiStateMu.Lock()
	deviceIDText = cfg.DeviceID
	uiStateMu.Unlock()

	inputStyle := uint32(WS_CHILD | WS_VISIBLE | WS_TABSTOP | ES_LEFT | ES_AUTOHSCROLL)
	readonlyStyle := uint32(WS_CHILD | WS_VISIBLE | WS_TABSTOP | ES_LEFT | ES_AUTOHSCROLL | ES_READONLY)
	hwndRemoteEdit = createWindow(0, "EDIT", "", inputStyle, 0, 0, 100, 30, hwndMain, IDC_REMOTE)
	hwndPinEdit = createWindow(0, "EDIT", "", inputStyle|ES_PASSWORD, 0, 0, 100, 30, hwndMain, IDC_PIN)
	hwndDeviceIDEdit = createWindow(0, "EDIT", formatDeviceID(cfg.DeviceID), readonlyStyle, 0, 0, 100, 30, hwndMain, 0)
	hwndHostAddressEdit = createWindow(0, "EDIT", hostAddressText, readonlyStyle, 0, 0, 100, 30, hwndMain, 0)
	hwndHostPINEdit = createWindow(0, "EDIT", hostPINText, readonlyStyle, 0, 0, 100, 30, hwndMain, 0)
	for _, h := range []syscall.Handle{hwndRemoteEdit, hwndPinEdit, hwndHostAddressEdit, hwndHostPINEdit} {
		pSendMessageW.Call(uintptr(h), WM_SETFONT, uintptr(fontBody), 1)
	}
	pSendMessageW.Call(uintptr(hwndDeviceIDEdit), WM_SETFONT, uintptr(fontMono), 1)
	pSendMessageW.Call(uintptr(hwndRemoteEdit), EM_SETCUEBANNER, 1, uintptr(unsafe.Pointer(utf16("192.168.1.20:45900"))))
	pSendMessageW.Call(uintptr(hwndPinEdit), EM_SETCUEBANNER, 1, uintptr(unsafe.Pointer(utf16("6-digit PIN"))))
}

func showControl(hwnd syscall.Handle, show bool) {
	if hwnd == 0 {
		return
	}
	if show {
		pShowWindow.Call(uintptr(hwnd), SW_SHOW)
	} else {
		pShowWindow.Call(uintptr(hwnd), SW_HIDE)
	}
}

func copyValue(label, value string) {
	value = strings.TrimSpace(value)
	if value == "" || value == "—" || strings.EqualFold(value, "Not receiving") {
		uiLog(label + " is not available yet")
		return
	}
	if err := setClipboardText(value); err != nil {
		uiLog("Copy failed: " + err.Error())
		return
	}
	uiLog(label + " copied to clipboard")
}

func formatDeviceID(id string) string {
	if len(id) == 9 {
		return id[:3] + "  " + id[3:6] + "  " + id[6:]
	}
	return id
}

func mainHitTest(x, y int) int {
	for id, rc := range mainHitRects {
		if rectContains(rc, x, y) {
			return id
		}
	}
	return 0
}

func drawMainButton(hdc uintptr, id int, label string, rc RECT, primary, danger, enabled bool) {
	mainHitRects[id] = rc
	hovered := mainHoverID == id
	pressed := mainPressedID == id
	fill := rgb(255, 255, 255)
	border := rgb(213, 220, 231)
	text := rgb(39, 49, 68)
	if primary {
		fill = rgb(39, 103, 236)
		border = rgb(39, 103, 236)
		text = rgb(255, 255, 255)
	}
	if danger {
		fill = rgb(255, 246, 247)
		border = rgb(239, 161, 170)
		text = rgb(185, 45, 62)
	}
	if hovered && enabled {
		if primary {
			fill = rgb(26, 86, 216)
			border = rgb(26, 86, 216)
		} else if danger {
			fill = rgb(255, 237, 240)
		} else {
			fill = rgb(246, 249, 253)
			border = rgb(174, 188, 208)
		}
	}
	if pressed && enabled {
		if primary {
			fill = rgb(22, 73, 183)
		} else {
			fill = rgb(237, 242, 249)
		}
	}
	if !enabled {
		fill = rgb(246, 248, 251)
		border = rgb(227, 232, 240)
		text = rgb(155, 165, 181)
	}
	roundRectColor(hdc, rc, 12, fill, border)
	drawText(hdc, label, rc, fontBody, text, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
}

func drawToggleCard(hdc uintptr, id int, title, subtitle string, rc RECT, enabled bool) {
	mainHitRects[id] = rc
	hovered := mainHoverID == id
	fill := rgb(255, 255, 255)
	border := rgb(222, 228, 237)
	if hovered {
		fill = rgb(249, 251, 255)
		border = rgb(177, 193, 216)
	}
	roundRectColor(hdc, rc, 16, fill, border)
	drawText(hdc, title, RECT{rc.Left + 18, rc.Top + 12, rc.Right - 72, rc.Top + 35}, fontBody, rgb(35, 45, 64), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	drawText(hdc, subtitle, RECT{rc.Left + 18, rc.Top + 36, rc.Right - 72, rc.Bottom - 8}, fontSmall, rgb(112, 124, 145), DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	toggle := RECT{rc.Right - 58, rc.Top + 22, rc.Right - 16, rc.Top + 44}
	tfill := rgb(204, 212, 224)
	tborder := rgb(190, 200, 214)
	if enabled {
		tfill = rgb(39, 103, 236)
		tborder = rgb(39, 103, 236)
	}
	roundRectColor(hdc, toggle, 20, tfill, tborder)
	knobX := toggle.Left + 3
	if enabled {
		knobX = toggle.Right - 19
	}
	brush, _, _ := pCreateSolidBrush.Call(rgb(255, 255, 255))
	pen, _, _ := pCreatePen.Call(PS_SOLID, 1, rgb(255, 255, 255))
	ob, _, _ := pSelectObject.Call(hdc, brush)
	op, _, _ := pSelectObject.Call(hdc, pen)
	pEllipse.Call(hdc, uintptr(knobX), uintptr(toggle.Top+3), uintptr(knobX+16), uintptr(toggle.Top+19))
	pSelectObject.Call(hdc, ob)
	pSelectObject.Call(hdc, op)
	pDeleteObject.Call(brush)
	pDeleteObject.Call(pen)
}

func handleMainAction(id int) {
	switch id {
	case IDC_NAV_HOME, IDC_NAV_SESSIONS, IDC_NAV_PERMISSIONS, IDC_NAV_ABOUT:
		mainPage = id
	case IDC_COPY_DEVICE:
		uiStateMu.RLock()
		v := formatDeviceID(deviceIDText)
		uiStateMu.RUnlock()
		copyValue("Device ID", v)
	case IDC_COPY_ADDRESS:
		uiStateMu.RLock()
		v := hostAddressText
		uiStateMu.RUnlock()
		copyValue("Direct address", v)
	case IDC_COPY_PIN:
		uiStateMu.RLock()
		v := hostPINText
		uiStateMu.RUnlock()
		copyValue("One-time PIN", v)
	case IDC_START_HOST:
		go startHost()
	case IDC_STOP_HOST:
		stopHost()
	case IDC_CONNECT:
		go connectRemote()
	case IDC_ALLOW_CTRL:
		uiStateMu.Lock()
		allowControlSetting = !allowControlSetting
		uiStateMu.Unlock()
		syncActivePermissions()
	case IDC_ALLOW_CLIP:
		uiStateMu.Lock()
		allowClipboardSetting = !allowClipboardSetting
		uiStateMu.Unlock()
		syncActivePermissions()
	case IDC_ALLOW_FILE:
		uiStateMu.Lock()
		allowFilesSetting = !allowFilesSetting
		uiStateMu.Unlock()
		syncActivePermissions()
	case IDC_SEND_CLIP:
		go sendClipboardToRemote()
	case IDC_GET_CLIP:
		go requestRemoteClipboard()
	case IDC_SEND_FILE:
		sendFileToRemote()
	case IDC_DISCONNECT:
		disconnectActive("Disconnected by user")
	}
	pInvalidateRect.Call(uintptr(hwndMain), 0, 0)
}

func syncActivePermissions() {
	uiStateMu.RLock()
	control := allowControlSetting
	clipboard := allowClipboardSetting
	files := allowFilesSetting
	uiStateMu.RUnlock()
	if s := getActiveSession(); s != nil && s.isHost {
		s.allowControl = control
		s.allowClipboard = clipboard
		s.allowFiles = files
		go func(active *Session) {
			_ = active.send(Message{
				Type:      "capabilities",
				Control:   control,
				Clipboard: clipboard,
				Files:     files,
			})
		}(s)
	}
	updateMobilePermissions(control, clipboard, files)
	uiLog("Host permissions updated for the active session")
}

func paintMain(hwnd syscall.Handle) {
	var ps PAINTSTRUCT
	hdc, _, _ := pBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
	defer pEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))

	var rc RECT
	pGetClientRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))
	cw, ch := int(rc.Right), int(rc.Bottom)
	if cw <= 0 || ch <= 0 {
		return
	}
	mem, _, _ := pCreateCompatibleDC.Call(hdc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, uintptr(cw), uintptr(ch))
	oldBmp, _, _ := pSelectObject.Call(mem, bmp)
	defer func() {
		pSelectObject.Call(mem, oldBmp)
		pDeleteObject.Call(bmp)
		pDeleteDC.Call(mem)
	}()

	mainHitRects = map[int]RECT{}
	fillRectColor(mem, RECT{0, 0, int32(cw), int32(ch)}, rgb(244, 247, 251))
	fillRectColor(mem, RECT{0, 0, int32(cw), 78}, rgb(255, 255, 255))
	fillRectColor(mem, RECT{0, 77, int32(cw), 78}, rgb(224, 230, 239))

	// Brand and top navigation. All tabs are real hit targets.
	roundRectColor(mem, RECT{24, 18, 64, 58}, 12, rgb(39, 103, 236), rgb(39, 103, 236))
	drawText(mem, "L", RECT{24, 18, 64, 58}, fontHeading, rgb(255, 255, 255), DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	drawText(mem, "LCT Remote Assist", RECT{76, 16, 230, 40}, fontHeading, rgb(28, 38, 56), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	drawText(mem, "RESILIENT", RECT{76, 39, 230, 59}, fontSmall, rgb(39, 103, 236), DT_LEFT|DT_VCENTER|DT_SINGLELINE)

	navs := []struct {
		id    int
		label string
		w     int32
	}{
		{IDC_NAV_HOME, "New session", 116},
		{IDC_NAV_SESSIONS, "Sessions", 94},
		{IDC_NAV_PERMISSIONS, "Permissions", 112},
		{IDC_NAV_ABOUT, "About", 76},
	}
	nx := int32(250)
	for _, n := range navs {
		nrc := RECT{nx, 18, nx + n.w, 59}
		mainHitRects[n.id] = nrc
		if mainPage == n.id {
			roundRectColor(mem, nrc, 12, rgb(235, 241, 255), rgb(196, 211, 243))
			drawText(mem, n.label, nrc, fontBody, rgb(31, 82, 193), DT_CENTER|DT_VCENTER|DT_SINGLELINE)
			fillRectColor(mem, RECT{nrc.Left + 18, 74, nrc.Right - 18, 78}, rgb(39, 103, 236))
		} else {
			drawText(mem, n.label, nrc, fontBody, rgb(87, 99, 119), DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		}
		nx += n.w + 8
	}

	uiStateMu.RLock()
	status := statusText
	addr := hostAddressText
	pin := hostPINText
	devID := deviceIDText
	allowCtrl := allowControlSetting
	allowClip := allowClipboardSetting
	allowFiles := allowFilesSetting
	logs := append([]string(nil), activityHistory...)
	uiStateMu.RUnlock()

	statusFill, statusTextColor := rgb(239, 243, 249), rgb(91, 103, 122)
	lower := strings.ToLower(status)
	if strings.Contains(lower, "connected") || strings.Contains(lower, "ready") {
		statusFill, statusTextColor = rgb(229, 248, 239), rgb(34, 125, 84)
	} else if strings.Contains(lower, "fail") || strings.Contains(lower, "error") {
		statusFill, statusTextColor = rgb(255, 237, 239), rgb(177, 49, 64)
	}
	pillW := int32(180)
	statusRC := RECT{int32(cw) - pillW - 24, 20, int32(cw) - 24, 57}
	roundRectColor(mem, statusRC, 18, statusFill, statusFill)
	fillRectColor(mem, RECT{statusRC.Left + 15, statusRC.Top + 16, statusRC.Left + 21, statusRC.Top + 22}, statusTextColor)
	drawText(mem, status, RECT{statusRC.Left + 28, statusRC.Top, statusRC.Right - 12, statusRC.Bottom}, fontSmall, statusTextColor, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)

	margin := int32(28)
	left, right := margin, int32(cw)-margin
	top := int32(102)
	if right-left < 780 {
		right = left + 780
	}

	// Hide page-specific native fields first.
	for _, h := range []syscall.Handle{hwndRemoteEdit, hwndPinEdit, hwndDeviceIDEdit, hwndHostAddressEdit, hwndHostPINEdit} {
		showControl(h, false)
	}

	switch mainPage {
	case IDC_NAV_SESSIONS:
		drawText(mem, "Sessions", RECT{left, top, right, top + 36}, fontTitle, rgb(25, 35, 53), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		drawText(mem, "Live tools and a clear audit trail for every approved connection.", RECT{left, top + 39, right, top + 66}, fontBody, rgb(102, 115, 137), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		activeCard := RECT{left, top + 86, left + 350, int32(ch) - 28}
		activityCard := RECT{activeCard.Right + 18, top + 86, right, int32(ch) - 28}
		roundRectColor(mem, activeCard, 20, rgb(255, 255, 255), rgb(222, 228, 237))
		roundRectColor(mem, activityCard, 20, rgb(255, 255, 255), rgb(222, 228, 237))
		drawText(mem, "ACTIVE SESSION", RECT{activeCard.Left + 22, activeCard.Top + 18, activeCard.Right - 22, activeCard.Top + 42}, fontSmall, rgb(39, 103, 236), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		active := getActiveSession()
		mobile := getMobileSession()
		if active == nil && mobile == nil {
			drawText(mem, "No device connected", RECT{activeCard.Left + 22, activeCard.Top + 58, activeCard.Right - 22, activeCard.Top + 90}, fontHeading, rgb(37, 47, 66), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
			drawText(mem, "Start or join a session from New session.", RECT{activeCard.Left + 22, activeCard.Top + 96, activeCard.Right - 22, activeCard.Top + 130}, fontSmall, rgb(111, 124, 145), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		} else if active != nil {
			drawText(mem, active.peer, RECT{activeCard.Left + 22, activeCard.Top + 55, activeCard.Right - 22, activeCard.Top + 86}, fontHeading, rgb(37, 47, 66), DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
			drawText(mem, "Encrypted Windows session", RECT{activeCard.Left + 22, activeCard.Top + 88, activeCard.Right - 22, activeCard.Top + 113}, fontSmall, rgb(45, 145, 101), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
			by := activeCard.Top + 142
			drawMainButton(mem, IDC_SEND_CLIP, "Send clipboard", RECT{activeCard.Left + 22, by, activeCard.Right - 22, by + 40}, false, false, active.allowClipboard)
			drawMainButton(mem, IDC_GET_CLIP, "Get clipboard", RECT{activeCard.Left + 22, by + 50, activeCard.Right - 22, by + 90}, false, false, active.allowClipboard)
			drawMainButton(mem, IDC_SEND_FILE, "Send file", RECT{activeCard.Left + 22, by + 100, activeCard.Right - 22, by + 140}, false, false, active.allowFiles)
			drawMainButton(mem, IDC_DISCONNECT, "Disconnect", RECT{activeCard.Left + 22, activeCard.Bottom - 60, activeCard.Right - 22, activeCard.Bottom - 20}, false, true, true)
		} else {
			drawText(mem, mobile.peer, RECT{activeCard.Left + 22, activeCard.Top + 55, activeCard.Right - 22, activeCard.Top + 86}, fontHeading, rgb(37, 47, 66), DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
			drawText(mem, "Encrypted Android controller", RECT{activeCard.Left + 22, activeCard.Top + 88, activeCard.Right - 22, activeCard.Top + 113}, fontSmall, rgb(45, 145, 101), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
			drawText(mem, "Touch, trackpad, keyboard, clipboard and uploads follow the host permission switches.", RECT{activeCard.Left + 22, activeCard.Top + 132, activeCard.Right - 22, activeCard.Top + 188}, fontSmall, rgb(111, 124, 145), DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
			drawMainButton(mem, IDC_DISCONNECT, "Disconnect", RECT{activeCard.Left + 22, activeCard.Bottom - 60, activeCard.Right - 22, activeCard.Bottom - 20}, false, true, true)
		}
		drawText(mem, "ACTIVITY", RECT{activityCard.Left + 22, activityCard.Top + 18, activityCard.Right - 22, activityCard.Top + 42}, fontSmall, rgb(39, 103, 236), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		if len(logs) == 0 {
			drawText(mem, "No activity yet.", RECT{activityCard.Left + 22, activityCard.Top + 58, activityCard.Right - 22, activityCard.Top + 90}, fontBody, rgb(111, 124, 145), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		} else {
			maxLines := int((activityCard.Bottom - activityCard.Top - 72) / 32)
			if maxLines < 1 {
				maxLines = 1
			}
			start := 0
			if len(logs) > maxLines {
				start = len(logs) - maxLines
			}
			y := activityCard.Top + 54
			for _, line := range logs[start:] {
				fillRectColor(mem, RECT{activityCard.Left + 23, y + 12, activityCard.Left + 29, y + 18}, rgb(39, 103, 236))
				drawText(mem, line, RECT{activityCard.Left + 40, y, activityCard.Right - 20, y + 30}, fontSmall, rgb(80, 94, 116), DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
				y += 32
			}
		}

	case IDC_NAV_PERMISSIONS:
		drawText(mem, "Permissions", RECT{left, top, right, top + 36}, fontTitle, rgb(25, 35, 53), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		drawText(mem, "The host stays in control. Every capability can be revoked during a session.", RECT{left, top + 39, right, top + 66}, fontBody, rgb(102, 115, 137), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		cardsTop := top + 90
		gap := int32(16)
		w := (right - left - gap*2) / 3
		drawToggleCard(mem, IDC_ALLOW_CTRL, "Mouse & keyboard", "Allow explicit Control mode", RECT{left, cardsTop, left + w, cardsTop + 94}, allowCtrl)
		drawToggleCard(mem, IDC_ALLOW_CLIP, "Clipboard text", "Consent-based text sync", RECT{left + w + gap, cardsTop, left + w*2 + gap, cardsTop + 94}, allowClip)
		drawToggleCard(mem, IDC_ALLOW_FILE, "File receiving", "Approve files up to 250 MB", RECT{left + w*2 + gap*2, cardsTop, right, cardsTop + 94}, allowFiles)
		security := RECT{left, cardsTop + 116, right, int32(ch) - 28}
		roundRectColor(mem, security, 20, rgb(255, 255, 255), rgb(222, 228, 237))
		drawText(mem, "SESSION SECURITY", RECT{security.Left + 24, security.Top + 18, security.Right - 24, security.Top + 42}, fontSmall, rgb(39, 103, 236), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		drawText(mem, "Visible approval and one-time access", RECT{security.Left + 24, security.Top + 56, security.Right - 24, security.Top + 88}, fontHeading, rgb(37, 47, 66), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		drawText(mem, "Each incoming connection requires the one-time PIN and a visible host approval. No hidden mode or silent persistence is included.", RECT{security.Left + 24, security.Top + 96, security.Right - 24, security.Top + 133}, fontBody, rgb(94, 108, 130), DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		rowY := security.Top + 160
		items := []struct{ a, b string }{
			{"Transport encryption", "Ephemeral ECDH + AES-256-GCM"},
			{"Session model", "One active peer with explicit host consent"},
			{"Remote pointer", "Separate collaboration cursor before Control mode"},
			{"Storage", "Configuration and logs remain on this computer"},
		}
		for _, it := range items {
			fillRectColor(mem, RECT{security.Left + 24, rowY + 14, security.Left + 30, rowY + 20}, rgb(39, 103, 236))
			drawText(mem, it.a, RECT{security.Left + 44, rowY, security.Left + 250, rowY + 32}, fontBody, rgb(42, 53, 72), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
			drawText(mem, it.b, RECT{security.Left + 260, rowY, security.Right - 24, rowY + 32}, fontSmall, rgb(100, 114, 136), DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
			rowY += 42
		}

	case IDC_NAV_ABOUT:
		drawText(mem, "About", RECT{left, top, right, top + 36}, fontTitle, rgb(25, 35, 53), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		drawText(mem, "A lightweight, consent-first remote support client.", RECT{left, top + 39, right, top + 66}, fontBody, rgb(102, 115, 137), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		card := RECT{left, top + 90, right, int32(ch) - 28}
		roundRectColor(mem, card, 22, rgb(255, 255, 255), rgb(222, 228, 237))
		roundRectColor(mem, RECT{card.Left + 26, card.Top + 26, card.Left + 94, card.Top + 94}, 20, rgb(39, 103, 236), rgb(39, 103, 236))
		drawText(mem, "L", RECT{card.Left + 26, card.Top + 26, card.Left + 94, card.Top + 94}, fontTitle, rgb(255, 255, 255), DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		drawText(mem, appName, RECT{card.Left + 118, card.Top + 28, card.Right - 28, card.Top + 60}, fontTitle, rgb(30, 40, 58), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		drawText(mem, appVersion, RECT{card.Left + 118, card.Top + 62, card.Right - 28, card.Top + 88}, fontBody, rgb(39, 103, 236), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		drawText(mem, "Resilient v0.4 adds latest-frame decoding, adaptive capture, reusable rendering buffers, non-blocking network actions, and the encrypted Android controller gateway.", RECT{card.Left + 28, card.Top + 126, card.Right - 28, card.Top + 175}, fontBody, rgb(83, 97, 119), DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		drawText(mem, "DIRECT MODE", RECT{card.Left + 28, card.Top + 208, card.Right - 28, card.Top + 232}, fontSmall, rgb(39, 103, 236), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		drawText(mem, "Works on LAN, VPN, or a reachable public IP. Global numeric-ID routing still requires hosted relay and NAT-traversal infrastructure.", RECT{card.Left + 28, card.Top + 238, card.Right - 28, card.Top + 278}, fontBody, rgb(83, 97, 119), DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)

	default: // New session
		drawText(mem, "Connect in seconds.", RECT{left, top, right, top + 38}, fontTitle, rgb(25, 35, 53), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		drawText(mem, "Direct, encrypted remote support with visible approval on the host computer.", RECT{left, top + 39, right, top + 66}, fontBody, rgb(102, 115, 137), DT_LEFT|DT_VCENTER|DT_SINGLELINE)

		connectCard := RECT{left, top + 84, right, top + 225}
		roundRectColor(mem, connectCard, 22, rgb(255, 255, 255), rgb(216, 224, 235))
		drawText(mem, "REMOTE ADDRESS", RECT{connectCard.Left + 24, connectCard.Top + 18, connectCard.Left + 390, connectCard.Top + 42}, fontSmall, rgb(39, 103, 236), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		drawText(mem, "SESSION PIN", RECT{connectCard.Right - 410, connectCard.Top + 18, connectCard.Right - 220, connectCard.Top + 42}, fontSmall, rgb(39, 103, 236), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		addrBox := RECT{connectCard.Left + 24, connectCard.Top + 52, connectCard.Right - 430, connectCard.Top + 98}
		pinBox := RECT{connectCard.Right - 410, connectCard.Top + 52, connectCard.Right - 220, connectCard.Top + 98}
		roundRectColor(mem, addrBox, 12, rgb(249, 251, 254), rgb(203, 213, 227))
		roundRectColor(mem, pinBox, 12, rgb(249, 251, 254), rgb(203, 213, 227))
		showControl(hwndRemoteEdit, true)
		showControl(hwndPinEdit, true)
		pMoveWindow.Call(uintptr(hwndRemoteEdit), uintptr(addrBox.Left+12), uintptr(addrBox.Top+9), uintptr(addrBox.Right-addrBox.Left-24), uintptr(addrBox.Bottom-addrBox.Top-16), 1)
		pMoveWindow.Call(uintptr(hwndPinEdit), uintptr(pinBox.Left+12), uintptr(pinBox.Top+9), uintptr(pinBox.Right-pinBox.Left-24), uintptr(pinBox.Bottom-pinBox.Top-16), 1)
		drawMainButton(mem, IDC_CONNECT, "Connect securely", RECT{connectCard.Right - 200, connectCard.Top + 52, connectCard.Right - 24, connectCard.Top + 98}, true, false, getActiveSession() == nil && getMobileSession() == nil)
		drawText(mem, "The host must approve the session before screen viewing or control begins.", RECT{connectCard.Left + 24, connectCard.Top + 108, connectCard.Right - 24, connectCard.Bottom - 16}, fontSmall, rgb(111, 124, 145), DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)

		belowTop := connectCard.Bottom + 18
		gap := int32(18)
		leftW := (right - left - gap) * 56 / 100
		deviceCard := RECT{left, belowTop, left + leftW, int32(ch) - 28}
		policyCard := RECT{deviceCard.Right + gap, belowTop, right, int32(ch) - 28}
		roundRectColor(mem, deviceCard, 22, rgb(255, 255, 255), rgb(216, 224, 235))
		roundRectColor(mem, policyCard, 22, rgb(255, 255, 255), rgb(216, 224, 235))
		drawText(mem, "THIS DEVICE", RECT{deviceCard.Left + 24, deviceCard.Top + 18, deviceCard.Right - 24, deviceCard.Top + 42}, fontSmall, rgb(39, 103, 236), DT_LEFT|DT_VCENTER|DT_SINGLELINE)

		fieldLeft := deviceCard.Left + 24
		fieldRight := deviceCard.Right - 94
		labelY := deviceCard.Top + 50
		fieldH := int32(39)
		drawText(mem, "Device ID", RECT{fieldLeft, labelY, fieldRight, labelY + 22}, fontSmall, rgb(104, 117, 139), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		idBox := RECT{fieldLeft, labelY + 25, fieldRight, labelY + 25 + fieldH}
		roundRectColor(mem, idBox, 10, rgb(249, 251, 254), rgb(211, 220, 232))
		setTextIfDifferent(hwndDeviceIDEdit, formatDeviceID(devID))
		showControl(hwndDeviceIDEdit, true)
		pMoveWindow.Call(uintptr(hwndDeviceIDEdit), uintptr(idBox.Left+10), uintptr(idBox.Top+6), uintptr(idBox.Right-idBox.Left-20), uintptr(idBox.Bottom-idBox.Top-11), 1)
		drawMainButton(mem, IDC_COPY_DEVICE, "Copy", RECT{deviceCard.Right - 82, idBox.Top, deviceCard.Right - 24, idBox.Bottom}, false, false, true)

		labelY = idBox.Bottom + 12
		drawText(mem, "Direct address", RECT{fieldLeft, labelY, fieldRight, labelY + 22}, fontSmall, rgb(104, 117, 139), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		addrDisplay := RECT{fieldLeft, labelY + 25, fieldRight, labelY + 25 + fieldH}
		roundRectColor(mem, addrDisplay, 10, rgb(249, 251, 254), rgb(211, 220, 232))
		setTextIfDifferent(hwndHostAddressEdit, addr)
		showControl(hwndHostAddressEdit, true)
		pMoveWindow.Call(uintptr(hwndHostAddressEdit), uintptr(addrDisplay.Left+10), uintptr(addrDisplay.Top+7), uintptr(addrDisplay.Right-addrDisplay.Left-20), uintptr(addrDisplay.Bottom-addrDisplay.Top-13), 1)
		drawMainButton(mem, IDC_COPY_ADDRESS, "Copy", RECT{deviceCard.Right - 82, addrDisplay.Top, deviceCard.Right - 24, addrDisplay.Bottom}, false, false, addr != "Not receiving")

		labelY = addrDisplay.Bottom + 12
		drawText(mem, "One-time PIN", RECT{fieldLeft, labelY, fieldRight, labelY + 22}, fontSmall, rgb(104, 117, 139), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		pinDisplay := RECT{fieldLeft, labelY + 25, fieldRight, labelY + 25 + fieldH}
		roundRectColor(mem, pinDisplay, 10, rgb(249, 251, 254), rgb(211, 220, 232))
		setTextIfDifferent(hwndHostPINEdit, pin)
		showControl(hwndHostPINEdit, true)
		pMoveWindow.Call(uintptr(hwndHostPINEdit), uintptr(pinDisplay.Left+10), uintptr(pinDisplay.Top+7), uintptr(pinDisplay.Right-pinDisplay.Left-20), uintptr(pinDisplay.Bottom-pinDisplay.Top-13), 1)
		drawMainButton(mem, IDC_COPY_PIN, "Copy", RECT{deviceCard.Right - 82, pinDisplay.Top, deviceCard.Right - 24, pinDisplay.Bottom}, false, false, pin != "—")

		listenerMu.Lock()
		receiving := listener != nil
		listenerMu.Unlock()
		btnY := deviceCard.Bottom - 58
		if receiving {
			drawMainButton(mem, IDC_STOP_HOST, "Stop receiving", RECT{deviceCard.Left + 24, btnY, deviceCard.Right - 24, deviceCard.Bottom - 18}, false, true, true)
		} else {
			drawMainButton(mem, IDC_START_HOST, "Start receiving", RECT{deviceCard.Left + 24, btnY, deviceCard.Right - 24, deviceCard.Bottom - 18}, true, false, true)
		}

		drawText(mem, "HOST PERMISSIONS", RECT{policyCard.Left + 22, policyCard.Top + 18, policyCard.Right - 22, policyCard.Top + 42}, fontSmall, rgb(39, 103, 236), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		ty := policyCard.Top + 52
		drawToggleCard(mem, IDC_ALLOW_CTRL, "Mouse & keyboard", "Remote Control mode", RECT{policyCard.Left + 20, ty, policyCard.Right - 20, ty + 70}, allowCtrl)
		drawToggleCard(mem, IDC_ALLOW_CLIP, "Clipboard text", "Send and request text", RECT{policyCard.Left + 20, ty + 82, policyCard.Right - 20, ty + 152}, allowClip)
		drawToggleCard(mem, IDC_ALLOW_FILE, "File receive", "Approve incoming files", RECT{policyCard.Left + 20, ty + 164, policyCard.Right - 20, ty + 234}, allowFiles)
		if policyCard.Bottom > ty+286 {
			drawText(mem, "Every incoming session still requires visible approval.", RECT{policyCard.Left + 22, policyCard.Bottom - 45, policyCard.Right - 22, policyCard.Bottom - 18}, fontSmall, rgb(103, 117, 139), DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		}
	}

	pBitBlt.Call(hdc, 0, 0, uintptr(cw), uintptr(ch), mem, 0, 0, SRCCOPY)
}

func mainWndProc(hwnd syscall.Handle, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		paintMain(hwnd)
		return 0
	case WM_SIZE:
		pInvalidateRect.Call(uintptr(hwnd), 0, 1)
		return 0
	case WM_DPICHANGED:
		suggested := (*RECT)(unsafe.Pointer(lParam))
		pSetWindowPos.Call(uintptr(hwnd), 0, uintptr(suggested.Left), uintptr(suggested.Top), uintptr(suggested.Right-suggested.Left), uintptr(suggested.Bottom-suggested.Top), 0)
		return 0
	case WM_MOUSEMOVE:
		x, y := pointFromLParam(lParam)
		id := mainHitTest(x, y)
		if id != mainHoverID {
			mainHoverID = id
			pInvalidateRect.Call(uintptr(hwnd), 0, 0)
		}
		return 0
	case WM_LBUTTONDOWN:
		x, y := pointFromLParam(lParam)
		mainPressedID = mainHitTest(x, y)
		pInvalidateRect.Call(uintptr(hwnd), 0, 0)
		return 0
	case WM_LBUTTONUP:
		x, y := pointFromLParam(lParam)
		id := mainHitTest(x, y)
		if id != 0 && id == mainPressedID {
			handleMainAction(id)
		}
		mainPressedID = 0
		pInvalidateRect.Call(uintptr(hwnd), 0, 0)
		return 0
	case WM_CTLCOLOREDIT:
		pSetTextColor.Call(wParam, rgb(38, 48, 66))
		pSetBkColor.Call(wParam, rgb(255, 255, 255))
		return uintptr(brushEdit)
	case WM_COMMAND:
		return 0
	case WM_APP_LOG:
		flushLogs()
		return 0
	case WM_APP_STATUS:
		flushStatus()
		return 0
	case WM_APP_INCOMING:
		handleIncomingUI()
		return 0
	case WM_APP_SHOWVIEW:
		showViewerUI()
		return 0
	case WM_APP_FILEASK:
		handleFileAskUI()
		return 0
	case WM_APP_APPROVAL:
		handleApprovalUI()
		return 0
	case WM_CLOSE:
		stopHost()
		disconnectActive("Application closing")
		pDestroyWindow.Call(uintptr(hwnd))
		return 0
	case WM_DESTROY:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return r
}

func viewWndProc(hwnd syscall.Handle, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		paintViewer(hwnd)
		return 0
	case WM_APP_NEWFRAME:
		viewerRepaintPending.Store(false)
		pInvalidateRect.Call(uintptr(hwnd), 0, 0)
		return 0
	case WM_SIZE:
		pInvalidateRect.Call(uintptr(hwnd), 0, 1)
		return 0
	case WM_DPICHANGED:
		suggested := (*RECT)(unsafe.Pointer(lParam))
		pSetWindowPos.Call(uintptr(hwnd), 0, uintptr(suggested.Left), uintptr(suggested.Top), uintptr(suggested.Right-suggested.Left), uintptr(suggested.Bottom-suggested.Top), 0)
		return 0
	case WM_MOUSEMOVE:
		x, y := pointFromLParam(lParam)
		if y < viewerToolbarHeight {
			id := viewerHitTest(x, y)
			if id != viewerHoverID {
				viewerHoverID = id
				pInvalidateRect.Call(uintptr(hwnd), 0, 0)
			}
		} else {
			if viewerHoverID != 0 {
				viewerHoverID = 0
				pInvalidateRect.Call(uintptr(hwnd), 0, 0)
			}
			sendViewerMouse(msg, wParam, lParam)
		}
		return 0
	case WM_LBUTTONDOWN:
		x, y := pointFromLParam(lParam)
		if y < viewerToolbarHeight {
			viewerPressedID = viewerHitTest(x, y)
			pInvalidateRect.Call(uintptr(hwnd), 0, 0)
			return 0
		}
		sendViewerMouse(msg, wParam, lParam)
		return 0
	case WM_LBUTTONUP:
		x, y := pointFromLParam(lParam)
		if y < viewerToolbarHeight {
			id := viewerHitTest(x, y)
			if id != 0 && id == viewerPressedID {
				handleViewerAction(id)
			}
			viewerPressedID = 0
			pInvalidateRect.Call(uintptr(hwnd), 0, 0)
			return 0
		}
		sendViewerMouse(msg, wParam, lParam)
		return 0
	case WM_RBUTTONDOWN, WM_RBUTTONUP, WM_MBUTTONDOWN, WM_MBUTTONUP, WM_MOUSEWHEEL:
		sendViewerMouse(msg, wParam, lParam)
		return 0
	case WM_KEYDOWN, WM_KEYUP, WM_SYSKEYDOWN, WM_SYSKEYUP:
		s := getActiveSession()
		if s != nil && s.allowControl && viewerControlMode.Load() {
			s.queueControl(Message{Type: "key", Key: uint32(wParam), Down: msg == WM_KEYDOWN || msg == WM_SYSKEYDOWN})
		}
		return 0
	case WM_CLOSE:
		hwndViewer = 0
		disconnectActive("Viewer closed")
		pDestroyWindow.Call(uintptr(hwnd))
		return 0
	case WM_DESTROY:
		hwndViewer = 0
		releaseViewerBackBuffer()
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return r
}

func createWindow(ex uint32, class, title string, style uint32, x, y, w, h int32, parent syscall.Handle, menu uintptr) syscall.Handle {
	r, _, _ := pCreateWindowExW.Call(uintptr(ex), uintptr(unsafe.Pointer(utf16(class))), uintptr(unsafe.Pointer(utf16(title))), uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), uintptr(parent), menu, uintptr(hInst), 0)
	return syscall.Handle(r)
}

func messageLoop() {
	var msg MSG
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func utf16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func setText(hwnd syscall.Handle, s string) {
	pSetWindowTextW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(utf16(s))))
}
func setTextIfDifferent(hwnd syscall.Handle, s string) {
	if hwnd != 0 && getText(hwnd) != s {
		setText(hwnd, s)
	}
}
func getText(hwnd syscall.Handle) string {
	n, _, _ := pGetWindowTextLengthW.Call(uintptr(hwnd))
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}
func checked(hwnd syscall.Handle) bool {
	r, _, _ := pSendMessageW.Call(uintptr(hwnd), BM_GETCHECK, 0, 0)
	return r == BST_CHECKED
}
func messageBox(title, text string, flags uintptr) int {
	r, _, _ := pMessageBoxW.Call(uintptr(hwndMain), uintptr(unsafe.Pointer(utf16(text))), uintptr(unsafe.Pointer(utf16(title))), flags)
	return int(r)
}

func uiLog(s string) {
	logMu.Lock()
	logQueue = append(logQueue, time.Now().Format("15:04:05")+"  "+s)
	logMu.Unlock()
	if hwndMain != 0 {
		pPostMessageW.Call(uintptr(hwndMain), WM_APP_LOG, 0, 0)
	}
}

func flushLogs() {
	logMu.Lock()
	q := append([]string(nil), logQueue...)
	logQueue = nil
	logMu.Unlock()
	if len(q) == 0 {
		return
	}
	uiStateMu.Lock()
	activityHistory = append(activityHistory, q...)
	if len(activityHistory) > 100 {
		activityHistory = append([]string(nil), activityHistory[len(activityHistory)-100:]...)
	}
	uiStateMu.Unlock()
	if hwndMain != 0 {
		pInvalidateRect.Call(uintptr(hwndMain), 0, 0)
	}
}

func uiStatus(s string) {
	statusMu.Lock()
	statusQueue = append(statusQueue, s)
	statusMu.Unlock()
	if hwndMain != 0 {
		pPostMessageW.Call(uintptr(hwndMain), WM_APP_STATUS, 0, 0)
	}
}

func flushStatus() {
	statusMu.Lock()
	var latest string
	if len(statusQueue) > 0 {
		latest = statusQueue[len(statusQueue)-1]
	}
	statusQueue = nil
	statusMu.Unlock()
	if latest != "" {
		uiStateMu.Lock()
		statusText = latest
		uiStateMu.Unlock()
	}
	if hwndMain != 0 {
		pInvalidateRect.Call(uintptr(hwndMain), 0, 0)
	}
}

func setHostIdentity(address, pin string) {
	uiStateMu.Lock()
	hostAddressText = address
	hostPINText = pin
	uiStateMu.Unlock()
	if hwndMain != 0 {
		pInvalidateRect.Call(uintptr(hwndMain), 0, 0)
	}
}

func loadConfig() Config {
	dir := filepath.Join(os.Getenv("APPDATA"), "LCTRemoteAssist")
	_ = os.MkdirAll(dir, 0700)
	path := filepath.Join(dir, "config.json")
	var c Config
	if b, e := os.ReadFile(path); e == nil {
		_ = json.Unmarshal(b, &c)
	}
	if len(c.DeviceID) != 9 {
		var b [8]byte
		_, _ = rand.Read(b[:])
		c.DeviceID = fmt.Sprintf("%09d", binary.BigEndian.Uint64(b[:])%1000000000)
		data, _ := json.MarshalIndent(c, "", "  ")
		_ = os.WriteFile(path, data, 0600)
	}
	return c
}

func localAddress() string {
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if ipnet, ok := a.(*net.IPNet); ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
			return net.JoinHostPort(ipnet.IP.String(), strconv.Itoa(defaultPort))
		}
	}
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(defaultPort))
}
func generatePIN() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("%06d", binary.BigEndian.Uint32(b[:])%1000000)
}

func startHost() {
	listenerMu.Lock()
	if listener != nil {
		listenerMu.Unlock()
		uiLog("Receiver already running")
		return
	}
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", defaultPort))
	if err != nil {
		listenerMu.Unlock()
		uiLog("Cannot listen: " + err.Error())
		uiStatus("Receiver failed")
		return
	}
	listener = ln
	hostPIN = generatePIN()
	listenerMu.Unlock()
	setHostIdentity(localAddress(), hostPIN)
	startMobileGateway()
	uiStatus("Ready to receive")
	uiLog("Receiving enabled on " + localAddress() + " with one-time PIN " + hostPIN)
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		if getActiveSession() != nil || getMobileSession() != nil {
			_ = conn.Close()
			uiLog("Rejected incoming connection because another session is active")
			continue
		}
		req := &incomingRequest{conn: conn, result: make(chan bool, 1)}
		incomingMu.Lock()
		incomingQueue = append(incomingQueue, req)
		incomingMu.Unlock()
		pPostMessageW.Call(uintptr(hwndMain), WM_APP_INCOMING, 0, 0)
		if !<-req.result {
			_ = conn.Close()
			continue
		}
		go acceptSession(conn)
	}
}
func stopHost() {
	listenerMu.Lock()
	if listener != nil {
		_ = listener.Close()
		listener = nil
	}
	hostPIN = ""
	listenerMu.Unlock()
	stopMobileGateway()
	setHostIdentity("Not receiving", "—")
	uiStatus("Receiver stopped")
}
func handleIncomingUI() {
	incomingMu.Lock()
	if len(incomingQueue) == 0 {
		incomingMu.Unlock()
		return
	}
	req := incomingQueue[0]
	incomingQueue = incomingQueue[1:]
	incomingMu.Unlock()
	allow := messageBox("Incoming remote-support request", "A computer at "+req.conn.RemoteAddr().String()+" wants to connect.\n\nAllow this visible session?", MB_YESNO|MB_ICONQUESTION) == IDYES
	req.result <- allow
	if allow {
		uiLog("Approved incoming request from " + req.conn.RemoteAddr().String())
	} else {
		uiLog("Declined incoming request from " + req.conn.RemoteAddr().String())
	}
}

func requestVisibleApproval(title, text, peer string) bool {
	req := &approvalRequest{title: title, text: text, peer: peer, result: make(chan bool, 1)}
	approvalMu.Lock()
	approvalQueue = append(approvalQueue, req)
	approvalMu.Unlock()
	pPostMessageW.Call(uintptr(hwndMain), WM_APP_APPROVAL, 0, 0)
	select {
	case allowed := <-req.result:
		return allowed
	case <-time.After(45 * time.Second):
		return false
	}
}

func handleApprovalUI() {
	approvalMu.Lock()
	if len(approvalQueue) == 0 {
		approvalMu.Unlock()
		return
	}
	req := approvalQueue[0]
	approvalQueue = approvalQueue[1:]
	approvalMu.Unlock()
	allowed := messageBox(req.title, req.text, MB_YESNO|MB_ICONQUESTION) == IDYES
	req.result <- allowed
	if allowed {
		uiLog("Approved " + req.peer)
	} else {
		uiLog("Declined " + req.peer)
	}
}

func connectRemote() {
	if getActiveSession() != nil || getMobileSession() != nil {
		uiLog("A session is already active")
		return
	}
	addr := strings.TrimSpace(getText(hwndRemoteEdit))
	pin := strings.TrimSpace(getText(hwndPinEdit))
	if !strings.Contains(addr, ":") {
		addr = net.JoinHostPort(addr, strconv.Itoa(defaultPort))
	}
	if len(pin) != 6 {
		uiLog("Enter the host's six-digit one-time PIN")
		return
	}
	uiStatus("Connecting to " + addr)
	uiLog("Connecting to " + addr)
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		uiLog("Connection failed: " + err.Error())
		uiStatus("Connection failed")
		return
	}
	sc, err := clientHandshake(conn, pin)
	if err != nil {
		_ = conn.Close()
		uiLog("Secure handshake failed: " + err.Error())
		uiStatus("Authentication failed")
		return
	}
	s := newSession(sc, false, conn.RemoteAddr().String())
	setActiveSession(s)
	uiStatus("Connected to " + addr)
	uiLog("Secure session established with " + addr)
	go s.clientReceiveLoop()
	go s.clientPingLoop()
}
func acceptSession(conn net.Conn) {
	pin, nextPIN := consumeAndRotateHostPIN()
	if pin == "" {
		_ = conn.Close()
		return
	}
	uiStateMu.RLock()
	currentAddress := hostAddressText
	uiStateMu.RUnlock()
	setHostIdentity(currentAddress, nextPIN)
	sc, err := hostHandshake(conn, pin)
	if err != nil {
		_ = conn.Close()
		uiLog("Incoming authentication failed: " + err.Error())
		return
	}
	s := newSession(sc, true, conn.RemoteAddr().String())
	uiStateMu.RLock()
	s.allowControl = allowControlSetting
	s.allowClipboard = allowClipboardSetting
	s.allowFiles = allowFilesSetting
	uiStateMu.RUnlock()
	setActiveSession(s)
	uiStatus("Remote user connected")
	uiLog("Secure incoming session established with " + conn.RemoteAddr().String())
	w, h := screenSize()
	_ = s.send(Message{Type: "hello", W: w, H: h, Control: s.allowControl, Clipboard: s.allowClipboard, Files: s.allowFiles, Version: appVersion})
	go s.hostCaptureLoop()
	go s.hostReceiveLoop()
}

func setActiveSession(s *Session) {
	activeSessionMu.Lock()
	activeSession = s
	activeSessionMu.Unlock()
}
func getActiveSession() *Session {
	activeSessionMu.Lock()
	defer activeSessionMu.Unlock()
	return activeSession
}
func clearActiveSession(s *Session) {
	activeSessionMu.Lock()
	if activeSession == s {
		activeSession = nil
	}
	activeSessionMu.Unlock()
}
func disconnectActive(reason string) {
	if s := getActiveSession(); s != nil {
		go func(active *Session) {
			_ = active.sc.conn.SetWriteDeadline(time.Now().Add(400 * time.Millisecond))
			_ = active.send(Message{Type: "disconnect", Text: reason})
			active.close(reason)
		}(s)
	}
	disconnectMobile(reason)
}

type Message struct {
	Type      string
	Text      string
	Data      []byte
	Name      string
	Size      int64
	W, H      int
	X, Y      int
	Button    int
	Down      bool
	Wheel     int
	Key       uint32
	Control   bool
	Clipboard bool
	Files     bool
	Version   string
	Timestamp int64
}

type SecureConn struct {
	conn        net.Conn
	aead        cipher.AEAD
	sendPrefix  [4]byte
	recvPrefix  [4]byte
	sendCounter uint64
	recvCounter uint64
	sendMu      sync.Mutex
	recvMu      sync.Mutex
}

func clientHandshake(conn net.Conn, pin string) (*SecureConn, error) {
	_ = conn.SetDeadline(time.Now().Add(12 * time.Second))
	curve := ecdh.X25519()
	priv, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	cp := priv.PublicKey().Bytes()
	if _, err = conn.Write(cp); err != nil {
		return nil, err
	}
	hp := make([]byte, 32)
	if _, err = io.ReadFull(conn, hp); err != nil {
		return nil, err
	}
	pub, err := curve.NewPublicKey(hp)
	if err != nil {
		return nil, err
	}
	shared, err := priv.ECDH(pub)
	if err != nil {
		return nil, err
	}
	transcript := append(append([]byte{}, cp...), hp...)
	key := deriveKey(shared, pin, transcript)
	mac := authMAC(key, "client", transcript)
	if _, err = conn.Write(mac); err != nil {
		return nil, err
	}
	expected := authMAC(key, "host", transcript)
	got := make([]byte, 32)
	if _, err = io.ReadFull(conn, got); err != nil {
		return nil, err
	}
	if !hmac.Equal(got, expected) {
		return nil, errors.New("host authentication failed")
	}
	_ = conn.SetDeadline(time.Time{})
	return newSecureConn(conn, key, "client"), nil
}
func hostHandshake(conn net.Conn, pin string) (*SecureConn, error) {
	_ = conn.SetDeadline(time.Now().Add(12 * time.Second))
	curve := ecdh.X25519()
	cp := make([]byte, 32)
	if _, err := io.ReadFull(conn, cp); err != nil {
		return nil, err
	}
	priv, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	hp := priv.PublicKey().Bytes()
	if _, err = conn.Write(hp); err != nil {
		return nil, err
	}
	pub, err := curve.NewPublicKey(cp)
	if err != nil {
		return nil, err
	}
	shared, err := priv.ECDH(pub)
	if err != nil {
		return nil, err
	}
	transcript := append(append([]byte{}, cp...), hp...)
	key := deriveKey(shared, pin, transcript)
	got := make([]byte, 32)
	if _, err = io.ReadFull(conn, got); err != nil {
		return nil, err
	}
	if !hmac.Equal(got, authMAC(key, "client", transcript)) {
		return nil, errors.New("incorrect PIN or tampered handshake")
	}
	if _, err = conn.Write(authMAC(key, "host", transcript)); err != nil {
		return nil, err
	}
	_ = conn.SetDeadline(time.Time{})
	return newSecureConn(conn, key, "host"), nil
}
func deriveKey(shared []byte, pin string, transcript []byte) []byte {
	h := sha256.New()
	h.Write(shared)
	h.Write([]byte(pin))
	h.Write(transcript)
	return h.Sum(nil)
}
func authMAC(key []byte, role string, transcript []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(role))
	m.Write(transcript)
	return m.Sum(nil)
}
func newSecureConn(conn net.Conn, key []byte, role string) *SecureConn {
	block, _ := aes.NewCipher(key)
	aead, _ := cipher.NewGCM(block)
	sc := &SecureConn{conn: conn, aead: aead}
	a := sha256.Sum256(append(append([]byte{}, key...), []byte("client-send")...))
	b := sha256.Sum256(append(append([]byte{}, key...), []byte("host-send")...))
	if role == "client" {
		copy(sc.sendPrefix[:], a[:4])
		copy(sc.recvPrefix[:], b[:4])
	} else {
		copy(sc.sendPrefix[:], b[:4])
		copy(sc.recvPrefix[:], a[:4])
	}
	return sc
}
func nonce(prefix [4]byte, c uint64) []byte {
	n := make([]byte, 12)
	copy(n[:4], prefix[:])
	binary.BigEndian.PutUint64(n[4:], c)
	return n
}
func (s *SecureConn) Send(m Message) error {
	s.sendMu.Lock()
	defer s.sendMu.Unlock()
	var b bytes.Buffer
	if err := gob.NewEncoder(&b).Encode(m); err != nil {
		return err
	}
	n := nonce(s.sendPrefix, s.sendCounter)
	s.sendCounter++
	ct := s.aead.Seal(nil, n, b.Bytes(), nil)
	if len(ct) > 32*1024*1024 {
		return errors.New("message too large")
	}
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(ct)))
	if _, err := s.conn.Write(hdr[:]); err != nil {
		return err
	}
	_, err := s.conn.Write(ct)
	return err
}
func (s *SecureConn) Recv() (Message, error) {
	s.recvMu.Lock()
	defer s.recvMu.Unlock()
	var m Message
	var hdr [4]byte
	if _, err := io.ReadFull(s.conn, hdr[:]); err != nil {
		return m, err
	}
	ln := binary.BigEndian.Uint32(hdr[:])
	if ln == 0 || ln > 32*1024*1024 {
		return m, errors.New("invalid encrypted frame")
	}
	ct := make([]byte, ln)
	if _, err := io.ReadFull(s.conn, ct); err != nil {
		return m, err
	}
	n := nonce(s.recvPrefix, s.recvCounter)
	s.recvCounter++
	pt, err := s.aead.Open(nil, n, ct, nil)
	if err != nil {
		return m, errors.New("message authentication failed")
	}
	err = gob.NewDecoder(bytes.NewReader(pt)).Decode(&m)
	return m, err
}

type Session struct {
	sc                *SecureConn
	isHost            bool
	peer              string
	closed            atomic.Bool
	stop              chan struct{}
	controlCh         chan Message
	allowControl      bool
	allowClipboard    bool
	allowFiles        bool
	fileMu            sync.Mutex
	incomingFile      *os.File
	incomingRemaining int64
	incomingPath      string
}

func newSession(sc *SecureConn, isHost bool, peer string) *Session {
	s := &Session{sc: sc, isHost: isHost, peer: peer, stop: make(chan struct{}), controlCh: make(chan Message, 128)}
	go s.controlSendLoop()
	return s
}

func (s *Session) queueControl(m Message) {
	if s == nil || s.closed.Load() {
		return
	}
	select {
	case s.controlCh <- m:
	default:
		// Mouse motion may be safely coalesced. For discrete input, make room by
		// dropping the oldest queued event rather than blocking the UI thread.
		select {
		case <-s.controlCh:
		default:
		}
		select {
		case s.controlCh <- m:
		default:
		}
	}
}

func (s *Session) controlSendLoop() {
	for {
		select {
		case <-s.stop:
			return
		case m := <-s.controlCh:
			if err := s.send(m); err != nil {
				s.close("Input channel ended: " + err.Error())
				return
			}
		}
	}
}
func (s *Session) send(m Message) error {
	if s.closed.Load() {
		return errors.New("session closed")
	}
	return s.sc.Send(m)
}
func (s *Session) close(reason string) {
	if !s.closed.CompareAndSwap(false, true) {
		return
	}
	close(s.stop)
	_ = s.sc.conn.Close()
	s.fileMu.Lock()
	if s.incomingFile != nil {
		_ = s.incomingFile.Close()
		s.incomingFile = nil
	}
	s.fileMu.Unlock()
	clearActiveSession(s)
	if s.isHost {
		hideRemotePointer()
	}
	uiLog(reason)
	uiStatus("Idle")
	if hwndViewer != 0 {
		pPostMessageW.Call(uintptr(hwndViewer), WM_CLOSE, 0, 0)
	}
}
func (s *Session) hostCaptureLoop() {
	capturer, err := newScreenCapturer(maxFrameWidth)
	if err != nil {
		s.close("Screen capture could not start: " + err.Error())
		return
	}
	defer capturer.Close()

	lastCursorX, lastCursorY := -1, -1
	lastHash := uint64(0)
	lastFullFrame := time.Time{}
	delay := 120 * time.Millisecond

	for {
		timer := time.NewTimer(delay)
		select {
		case <-s.stop:
			timer.Stop()
			return
		case <-timer.C:
		}
		started := time.Now()
		if cx, cy, ok := currentCursorPosition(); ok && (cx != lastCursorX || cy != lastCursorY) {
			lastCursorX, lastCursorY = cx, cy
			_ = s.send(Message{Type: "host_cursor", X: cx, Y: cy})
		}
		force := lastFullFrame.IsZero() || time.Since(lastFullFrame) >= 1500*time.Millisecond
		data, w, h, hash, changed, err := capturer.CaptureJPEG(76, lastHash, force)
		if err != nil {
			uiLog("Screen capture error: " + err.Error())
			delay = 300 * time.Millisecond
			continue
		}
		lastHash = hash
		if !changed {
			delay = 160 * time.Millisecond
			continue
		}
		lastFullFrame = time.Now()
		if err = s.send(Message{Type: "screen", Data: data, W: w, H: h}); err != nil {
			s.close("Session ended: " + err.Error())
			return
		}
		elapsed := time.Since(started)
		switch {
		case elapsed > 300*time.Millisecond:
			delay = 320 * time.Millisecond
		case elapsed > 180*time.Millisecond:
			delay = 220 * time.Millisecond
		case elapsed > 100*time.Millisecond:
			delay = 150 * time.Millisecond
		default:
			delay = 100 * time.Millisecond
		}
	}
}

func (s *Session) hostReceiveLoop() {
	for {
		m, err := s.sc.Recv()
		if err != nil {
			s.close("Session ended: " + err.Error())
			return
		}
		switch m.Type {
		case "pointer":
			updateRemotePointer(m.X, m.Y, m.Down)
		case "mouse":
			if s.allowControl {
				injectMouse(m)
			}
		case "ping":
			_ = s.send(Message{Type: "pong", Timestamp: m.Timestamp})
		case "key":
			if s.allowControl {
				injectKey(m)
			}
		case "clipboard_set":
			if s.allowClipboard {
				_ = setClipboardText(m.Text)
			}
		case "clipboard_get":
			if s.allowClipboard {
				t, _ := getClipboardText()
				_ = s.send(Message{Type: "clipboard_value", Text: t})
			}
		case "file_start":
			s.handleFileStart(m)
		case "file_chunk":
			s.handleFileChunk(m)
		case "file_end":
			s.handleFileEnd()
		case "disconnect":
			s.close("Remote disconnected: " + m.Text)
			return
		}
	}
}
func (s *Session) clientReceiveLoop() {
	for {
		m, err := s.sc.Recv()
		if err != nil {
			s.close("Session ended: " + err.Error())
			return
		}
		switch m.Type {
		case "hello":
			viewerHostW = m.W
			viewerHostH = m.H
			s.allowControl = m.Control
			s.allowClipboard = m.Clipboard
			s.allowFiles = m.Files
			viewerMu.Lock()
			viewerPending = s
			viewerMu.Unlock()
			pPostMessageW.Call(uintptr(hwndMain), WM_APP_SHOWVIEW, 0, 0)
			uiLog(fmt.Sprintf("Remote capabilities — control:%v clipboard:%v files:%v", m.Control, m.Clipboard, m.Files))
		case "screen":
			submitViewerFrame(m.Data, m.W, m.H)
		case "capabilities":
			s.allowControl = m.Control
			s.allowClipboard = m.Clipboard
			s.allowFiles = m.Files
			if !s.allowControl {
				viewerControlMode.Store(false)
			}
			if hwndViewer != 0 {
				pInvalidateRect.Call(uintptr(hwndViewer), 0, 0)
			}
			uiLog(fmt.Sprintf("Permissions updated — control:%v clipboard:%v files:%v", m.Control, m.Clipboard, m.Files))
		case "host_cursor":
			viewerHostCursorMu.Lock()
			viewerHostCursorX = m.X
			viewerHostCursorY = m.Y
			viewerHostCursorVisible = true
			viewerHostCursorMu.Unlock()
			if hwndViewer != 0 {
				pInvalidateRect.Call(uintptr(hwndViewer), 0, 0)
			}
		case "pong":
			if m.Timestamp > 0 {
				viewerLatencyMS.Store(time.Since(time.Unix(0, m.Timestamp)).Milliseconds())
			}
		case "clipboard_value":
			_ = setClipboardText(m.Text)
			uiLog("Remote clipboard copied to this computer")
		case "file_start":
			s.handleFileStart(m)
		case "file_chunk":
			s.handleFileChunk(m)
		case "file_end":
			s.handleFileEnd()
		case "disconnect":
			s.close("Remote disconnected: " + m.Text)
			return
		}
	}
}

func (s *Session) clientPingLoop() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-s.stop:
			return
		case <-ticker.C:
			if err := s.send(Message{Type: "ping", Timestamp: time.Now().UnixNano()}); err != nil {
				return
			}
		}
	}
}

func currentCursorPosition() (int, int, bool) {
	var pt POINT
	r, _, _ := pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return int(pt.X), int(pt.Y), r != 0
}

func screenSize() (int, int) {
	w, _, _ := pGetSystemMetrics.Call(SM_CXSCREEN)
	h, _, _ := pGetSystemMetrics.Call(SM_CYSCREEN)
	return int(w), int(h)
}

type ScreenCapturer struct {
	maxW   int
	sw, sh int
	ow, oh int
	memDC  uintptr
	bmp    uintptr
	oldBmp uintptr
	buf    []byte
	rgba   *image.RGBA
}

func newScreenCapturer(maxW int) (*ScreenCapturer, error) {
	c := &ScreenCapturer{maxW: maxW}
	if err := c.ensure(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *ScreenCapturer) ensure() error {
	sw, sh := screenSize()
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
	c.buf = nil
	c.rgba = nil
}

func sampledFrameHash(buf []byte) uint64 {
	const offset = uint64(1469598103934665603)
	const prime = uint64(1099511628211)
	h := offset
	step := 64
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
	var enc bytes.Buffer
	enc.Grow(c.ow * c.oh / 2)
	if err := jpeg.Encode(&enc, c.rgba, &jpeg.Options{Quality: quality}); err != nil {
		return nil, 0, 0, 0, false, err
	}
	return enc.Bytes(), c.ow, c.oh, hash, true, nil
}

func captureScreen(maxW int) ([]byte, int, int, error) {
	c, err := newScreenCapturer(maxW)
	if err != nil {
		return nil, 0, 0, err
	}
	defer c.Close()
	data, w, h, _, _, err := c.CaptureJPEG(76, 0, true)
	return data, w, h, err
}

func submitViewerFrame(data []byte, w, h int) {
	if len(data) == 0 {
		return
	}
	frame := compressedFrame{data: data, w: w, h: h}
	select {
	case viewerCompressedCh <- frame:
	default:
		// Keep latency bounded: discard the stale compressed frame and retain only
		// the newest desktop state. Remote-control UX values freshness over history.
		select {
		case <-viewerCompressedCh:
		default:
		}
		select {
		case viewerCompressedCh <- frame:
		default:
		}
	}
}

func viewerDecodeLoop() {
	for frame := range viewerCompressedCh {
		img, err := jpeg.Decode(bytes.NewReader(frame.data))
		if err != nil {
			continue
		}
		bounds := img.Bounds()
		fw, fh := bounds.Dx(), bounds.Dy()
		rgba := image.NewRGBA(image.Rect(0, 0, fw, fh))
		draw.Draw(rgba, rgba.Bounds(), img, bounds.Min, draw.Src)
		bgra := make([]byte, fw*fh*4)
		for y := 0; y < fh; y++ {
			srcRow := y * rgba.Stride
			dstRow := y * fw * 4
			for x := 0; x < fw; x++ {
				si := srcRow + x*4
				di := dstRow + x*4
				bgra[di] = rgba.Pix[si+2]
				bgra[di+1] = rgba.Pix[si+1]
				bgra[di+2] = rgba.Pix[si]
				bgra[di+3] = 0
			}
		}
		viewerFrameMu.Lock()
		viewerFrameBGRA = bgra
		viewerFrameW = fw
		viewerFrameH = fh
		viewerHostW = frame.w
		viewerHostH = frame.h
		now := time.Now()
		frameCounter.Add(1)
		if now.Sub(frameWindowStart) >= time.Second {
			viewerFPS.Store(frameCounter.Swap(0))
			frameWindowStart = now
		}
		viewerFrameMu.Unlock()
		if hwndViewer != 0 && viewerRepaintPending.CompareAndSwap(false, true) {
			pPostMessageW.Call(uintptr(hwndViewer), WM_APP_NEWFRAME, 0, 0)
		}
	}
}

func showViewerUI() {
	if hwndViewer != 0 {
		return
	}
	viewerMu.Lock()
	s := viewerPending
	viewerPending = nil
	viewerMu.Unlock()
	if s == nil {
		return
	}
	viewerControlMode.Store(false)
	viewerRepaintPending.Store(false)
	viewerFrameMu.Lock()
	viewerFrameBGRA = nil
	viewerFrameW, viewerFrameH = 0, 0
	viewerFrameMu.Unlock()
	hwndViewer = createWindow(0, viewClass, "LCT Remote Assist — "+s.peer, WS_OVERLAPPEDWINDOW|WS_VISIBLE, CW_USEDEFAULT, CW_USEDEFAULT, 1180, 780, 0, 0)
	pShowWindow.Call(uintptr(hwndViewer), SW_SHOW)
	pUpdateWindow.Call(uintptr(hwndViewer))
}
func ensureViewerBackBuffer(hdc uintptr, w, h int) uintptr {
	if viewerBackDC != 0 && viewerBackBitmap != 0 && viewerBackW == w && viewerBackH == h {
		return uintptr(viewerBackDC)
	}
	releaseViewerBackBuffer()
	dc, _, _ := pCreateCompatibleDC.Call(hdc)
	if dc == 0 {
		return 0
	}
	bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, uintptr(w), uintptr(h))
	if bmp == 0 {
		pDeleteDC.Call(dc)
		return 0
	}
	old, _, _ := pSelectObject.Call(dc, bmp)
	viewerBackDC = syscall.Handle(dc)
	viewerBackBitmap = syscall.Handle(bmp)
	viewerBackOld = syscall.Handle(old)
	viewerBackW = w
	viewerBackH = h
	return dc
}

func releaseViewerBackBuffer() {
	if viewerBackDC != 0 {
		if viewerBackOld != 0 {
			pSelectObject.Call(uintptr(viewerBackDC), uintptr(viewerBackOld))
		}
		if viewerBackBitmap != 0 {
			pDeleteObject.Call(uintptr(viewerBackBitmap))
		}
		pDeleteDC.Call(uintptr(viewerBackDC))
	}
	viewerBackDC = 0
	viewerBackBitmap = 0
	viewerBackOld = 0
	viewerBackW = 0
	viewerBackH = 0
}

func paintViewer(hwnd syscall.Handle) {
	var ps PAINTSTRUCT
	hdc, _, _ := pBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
	defer pEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))

	var rc RECT
	pGetClientRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))
	cw, ch := int(rc.Right-rc.Left), int(rc.Bottom-rc.Top)
	if cw <= 0 || ch <= 0 {
		return
	}

	mem := ensureViewerBackBuffer(hdc, cw, ch)
	if mem == 0 {
		return
	}

	fillRectColor(mem, RECT{0, 0, int32(cw), int32(ch)}, rgb(8, 12, 23))
	fillRectColor(mem, RECT{0, 0, int32(cw), viewerToolbarHeight}, rgb(14, 19, 32))
	fillRectColor(mem, RECT{0, viewerToolbarHeight - 1, int32(cw), viewerToolbarHeight}, rgb(37, 46, 66))

	// Brand + connection status.
	roundRectColor(mem, RECT{16, 15, 52, 51}, 12, rgb(49, 192, 255), rgb(49, 192, 255))
	drawText(mem, "L", RECT{16, 15, 52, 51}, fontHeading, rgb(3, 20, 34), DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	drawText(mem, "LCT Remote Assist", RECT{64, 12, 230, 35}, fontHeading, rgb(241, 247, 255), DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	peer := "Secure session"
	if s := getActiveSession(); s != nil {
		peer = s.peer
	}
	drawText(mem, peer, RECT{64, 35, 230, 57}, fontSmall, rgb(138, 153, 180), DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)

	s := getActiveSession()
	controlEnabled := s != nil && s.allowControl
	x := int32(250)
	drawToolbarButton(mem, IDC_POINTER_MODE, "Pointer", RECT{x, 15, x + 100, 52}, !viewerControlMode.Load(), true)
	x += 110
	drawToolbarButton(mem, IDC_CONTROL_MODE, "Control", RECT{x, 15, x + 100, 52}, viewerControlMode.Load(), controlEnabled)
	x += 110
	drawToolbarButton(mem, IDC_VIEW_CLIP, "Clipboard", RECT{x, 15, x + 110, 52}, false, s != nil && s.allowClipboard)
	x += 120
	drawToolbarButton(mem, IDC_VIEW_FILE, "Send file", RECT{x, 15, x + 102, 52}, false, s != nil && s.allowFiles)

	right := int32(cw - 16)
	disconnect := RECT{right - 112, 15, right, 52}
	drawToolbarButton(mem, IDC_VIEW_DISCONNECT, "Disconnect", disconnect, false, s != nil)

	statsRight := disconnect.Left - 14
	lat := viewerLatencyMS.Load()
	fps := viewerFPS.Load()
	stats := fmt.Sprintf("%d ms  •  %d fps", lat, fps)
	drawText(mem, stats, RECT{statsRight - 170, 17, statsRight, 50}, fontSmall, rgb(146, 161, 188), DT_RIGHT|DT_VCENTER|DT_SINGLELINE)

	// Remote desktop canvas. The UI thread performs one blit only; decoding and
	// BGRA conversion are completed by the receiver worker before invalidation.
	canvasTop := viewerToolbarHeight
	canvasH := ch - canvasTop
	viewerFrameMu.RLock()
	w, h := viewerFrameW, viewerFrameH
	hostW, hostH := viewerHostW, viewerHostH
	if len(viewerFrameBGRA) == 0 || w == 0 || h == 0 {
		viewerFrameMu.RUnlock()
		drawText(mem, "Waiting for the first encrypted screen frame…", RECT{0, int32(canvasTop), int32(cw), int32(ch)}, fontBody, rgb(146, 161, 188), DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		pBitBlt.Call(hdc, 0, 0, uintptr(cw), uintptr(ch), mem, 0, 0, SRCCOPY)
		return
	}

	dw, dh := fitSize(w, h, cw-32, canvasH-32)
	dx, dy := (cw-dw)/2, canvasTop+(canvasH-dh)/2
	shadow := RECT{int32(dx - 4), int32(dy - 4), int32(dx + dw + 4), int32(dy + dh + 4)}
	roundRectColor(mem, shadow, 10, rgb(4, 7, 14), rgb(32, 41, 59))
	bmi := BITMAPINFO{BmiHeader: BITMAPINFOHEADER{BiSize: uint32(unsafe.Sizeof(BITMAPINFOHEADER{})), BiWidth: int32(w), BiHeight: -int32(h), BiPlanes: 1, BiBitCount: 32, BiCompression: BI_RGB}}
	pSetStretchBltMode.Call(mem, 4)
	pStretchDIBits.Call(mem, uintptr(dx), uintptr(dy), uintptr(dw), uintptr(dh), 0, 0, uintptr(w), uintptr(h), uintptr(unsafe.Pointer(&viewerFrameBGRA[0])), uintptr(unsafe.Pointer(&bmi)), DIB_RGB_COLORS, SRCCOPY)
	viewerFrameMu.RUnlock()

	// Host's physical cursor is rendered separately. The controller's native cursor remains independent.
	viewerHostCursorMu.RLock()
	hcx, hcy, hcv := viewerHostCursorX, viewerHostCursorY, viewerHostCursorVisible
	viewerHostCursorMu.RUnlock()
	if hcv && hostW > 0 && hostH > 0 {
		cx := dx + hcx*dw/hostW
		cy := dy + hcy*dh/hostH
		drawHostCursor(mem, cx, cy)
	}

	modeLabel := "COLLABORATION POINTER — remote clicks do not move the host cursor"
	if viewerControlMode.Load() {
		modeLabel = "REMOTE CONTROL — mouse and keyboard input are active"
	}
	pill := RECT{int32(dx + 14), int32(dy + dh - 42), int32(dx + minInt(dw-14, 430)), int32(dy + dh - 12)}
	roundRectColor(mem, pill, 14, rgb(11, 18, 31), rgb(49, 76, 104))
	drawText(mem, modeLabel, pill, fontSmall, rgb(203, 225, 243), DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)

	pBitBlt.Call(hdc, 0, 0, uintptr(cw), uintptr(ch), mem, 0, 0, SRCCOPY)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func fitSize(sw, sh, cw, ch int) (int, int) {
	if sw == 0 || sh == 0 || cw == 0 || ch == 0 {
		return 0, 0
	}
	if cw*sh <= ch*sw {
		return cw, cw * sh / sw
	}
	return ch * sw / sh, ch
}
func sendViewerMouse(msg uint32, wParam, lParam uintptr) {
	s := getActiveSession()
	if s == nil || hwndViewer == 0 {
		return
	}
	var rc RECT
	pGetClientRect.Call(uintptr(hwndViewer), uintptr(unsafe.Pointer(&rc)))
	cw, ch := int(rc.Right), int(rc.Bottom)-viewerToolbarHeight
	if cw <= 0 || ch <= 0 {
		return
	}
	viewerFrameMu.RLock()
	fw, fh := viewerHostW, viewerHostH
	viewerFrameMu.RUnlock()
	dw, dh := fitSize(fw, fh, cw, ch)
	dx, dy := (cw-dw)/2, viewerToolbarHeight+(ch-dh)/2
	x := int(int16(lParam & 0xffff))
	y := int(int16((lParam >> 16) & 0xffff))
	if x < dx || x >= dx+dw || y < dy || y >= dy+dh {
		return
	}
	rx := (x - dx) * fw / dw
	ry := (y - dy) * fh / dh

	button := 0
	down := false
	wheel := 0
	switch msg {
	case WM_LBUTTONDOWN:
		button, down = 1, true
	case WM_LBUTTONUP:
		button = 1
	case WM_RBUTTONDOWN:
		button, down = 2, true
	case WM_RBUTTONUP:
		button = 2
	case WM_MBUTTONDOWN:
		button, down = 3, true
	case WM_MBUTTONUP:
		button = 3
	case WM_MOUSEWHEEL:
		wheel = int(int16((wParam >> 16) & 0xffff))
	}

	// Collaboration pointer is independent from the host's physical Windows cursor.
	s.queueControl(Message{Type: "pointer", X: rx, Y: ry, Button: button, Down: down})

	if !s.allowControl || !viewerControlMode.Load() {
		return
	}
	s.queueControl(Message{Type: "mouse", X: rx, Y: ry, Button: button, Down: down, Wheel: wheel})
}
func injectMouse(m Message) {
	pSetCursorPos.Call(uintptr(m.X), uintptr(m.Y))
	var flag uintptr
	switch m.Button {
	case 1:
		if m.Down {
			flag = MOUSEEVENTF_LEFTDOWN
		} else {
			flag = MOUSEEVENTF_LEFTUP
		}
	case 2:
		if m.Down {
			flag = MOUSEEVENTF_RIGHTDOWN
		} else {
			flag = MOUSEEVENTF_RIGHTUP
		}
	case 3:
		if m.Down {
			flag = MOUSEEVENTF_MIDDLEDOWN
		} else {
			flag = MOUSEEVENTF_MIDDLEUP
		}
	}
	if flag != 0 {
		pMouseEvent.Call(flag, 0, 0, 0, 0)
	}
	if m.Wheel != 0 {
		pMouseEvent.Call(MOUSEEVENTF_WHEEL, 0, 0, uintptr(uint32(m.Wheel)), 0)
	}
}
func injectKey(m Message) {
	flags := uintptr(0)
	if !m.Down {
		flags = KEYEVENTF_KEYUP
	}
	pKeybdEvent.Call(uintptr(byte(m.Key)), 0, flags, 0)
}

func getClipboardText() (string, error) {
	if r, _, _ := pOpenClipboard.Call(uintptr(hwndMain)); r == 0 {
		return "", errors.New("OpenClipboard failed")
	}
	defer pCloseClipboard.Call()
	h, _, _ := pGetClipboardData.Call(CF_UNICODETEXT)
	if h == 0 {
		return "", errors.New("clipboard has no Unicode text")
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		return "", errors.New("GlobalLock failed")
	}
	defer pGlobalUnlock.Call(h)
	var u []uint16
	for i := uintptr(0); ; i += 2 {
		v := *(*uint16)(unsafe.Pointer(p + i))
		if v == 0 {
			break
		}
		u = append(u, v)
		if len(u) > 4*1024*1024 {
			return "", errors.New("clipboard text too large")
		}
	}
	return syscall.UTF16ToString(u), nil
}
func setClipboardText(text string) error {
	if r, _, _ := pOpenClipboard.Call(uintptr(hwndMain)); r == 0 {
		return errors.New("OpenClipboard failed")
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	u := syscall.StringToUTF16(text)
	size := uintptr(len(u) * 2)
	h, _, _ := pGlobalAlloc.Call(GMEM_MOVEABLE|GMEM_ZEROINIT, size)
	if h == 0 {
		return errors.New("GlobalAlloc failed")
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		pGlobalFree.Call(h)
		return errors.New("GlobalLock failed")
	}
	dst := unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(u))
	copy(dst, u)
	pGlobalUnlock.Call(h)
	r, _, _ := pSetClipboardData.Call(CF_UNICODETEXT, h)
	if r == 0 {
		pGlobalFree.Call(h)
		return errors.New("SetClipboardData failed")
	}
	return nil
}
func sendClipboardToRemote() {
	s := getActiveSession()
	if s == nil {
		uiLog("No active session")
		return
	}
	if !s.allowClipboard {
		uiLog("Remote side did not allow clipboard")
		return
	}
	t, err := getClipboardText()
	if err != nil {
		uiLog("Clipboard error: " + err.Error())
		return
	}
	if err = s.send(Message{Type: "clipboard_set", Text: t}); err != nil {
		uiLog("Clipboard send failed: " + err.Error())
	} else {
		uiLog("Clipboard text sent")
	}
}
func requestRemoteClipboard() {
	s := getActiveSession()
	if s == nil {
		uiLog("No active session")
		return
	}
	if !s.allowClipboard {
		uiLog("Remote side did not allow clipboard")
		return
	}
	_ = s.send(Message{Type: "clipboard_get"})
}

func chooseFile() string {
	buf := make([]uint16, 32768)
	filter := syscall.StringToUTF16("All files\x00*.*\x00\x00")
	title := utf16("Choose a file to send")
	ofn := OPENFILENAME{LStructSize: uint32(unsafe.Sizeof(OPENFILENAME{})), HwndOwner: hwndMain, LpstrFilter: &filter[0], NFilterIndex: 1, LpstrFile: &buf[0], NMaxFile: uint32(len(buf)), LpstrTitle: title, Flags: OFN_EXPLORER | OFN_FILEMUSTEXIST | OFN_PATHMUSTEXIST}
	r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}
func sendFileToRemote() {
	s := getActiveSession()
	if s == nil {
		uiLog("No active session")
		return
	}
	if !s.allowFiles {
		uiLog("Remote side did not allow files")
		return
	}
	path := chooseFile()
	if path == "" {
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		uiLog("File error: " + err.Error())
		return
	}
	if info.Size() > maxFileSize {
		uiLog("MVP file limit is 250 MB")
		return
	}
	go func() {
		f, err := os.Open(path)
		if err != nil {
			uiLog("File open failed: " + err.Error())
			return
		}
		defer f.Close()
		if err = s.send(Message{Type: "file_start", Name: filepath.Base(path), Size: info.Size()}); err != nil {
			uiLog("File send failed: " + err.Error())
			return
		}
		buf := make([]byte, 64*1024)
		var sent int64
		for {
			n, e := f.Read(buf)
			if n > 0 {
				chunk := append([]byte(nil), buf[:n]...)
				if err = s.send(Message{Type: "file_chunk", Data: chunk}); err != nil {
					uiLog("File send failed: " + err.Error())
					return
				}
				sent += int64(n)
			}
			if e == io.EOF {
				break
			}
			if e != nil {
				uiLog("File read failed: " + e.Error())
				return
			}
		}
		_ = s.send(Message{Type: "file_end"})
		uiLog(fmt.Sprintf("Sent %s (%d bytes)", info.Name(), sent))
	}()
}
func (s *Session) handleFileStart(m Message) {
	if !s.allowFiles || m.Size < 0 || m.Size > maxFileSize || filepath.Base(m.Name) != m.Name {
		return
	}
	req := &fileAskRequest{name: m.Name, size: m.Size, result: make(chan bool, 1)}
	fileAskMu.Lock()
	fileAskQueue = append(fileAskQueue, req)
	fileAskMu.Unlock()
	pPostMessageW.Call(uintptr(hwndMain), WM_APP_FILEASK, 0, 0)
	if !<-req.result {
		return
	}
	dir := filepath.Join(os.Getenv("USERPROFILE"), "Downloads", "LCT Remote Assist")
	_ = os.MkdirAll(dir, 0700)
	path := uniquePath(filepath.Join(dir, m.Name))
	f, err := os.Create(path)
	if err != nil {
		uiLog("Cannot receive file: " + err.Error())
		return
	}
	s.fileMu.Lock()
	s.incomingFile = f
	s.incomingRemaining = m.Size
	s.incomingPath = path
	s.fileMu.Unlock()
	uiLog("Receiving " + m.Name)
}
func (s *Session) handleFileChunk(m Message) {
	s.fileMu.Lock()
	defer s.fileMu.Unlock()
	if s.incomingFile == nil {
		return
	}
	if int64(len(m.Data)) > s.incomingRemaining {
		_ = s.incomingFile.Close()
		_ = os.Remove(s.incomingPath)
		s.incomingFile = nil
		uiLog("Rejected invalid file stream")
		return
	}
	n, err := s.incomingFile.Write(m.Data)
	s.incomingRemaining -= int64(n)
	if err != nil {
		_ = s.incomingFile.Close()
		s.incomingFile = nil
		uiLog("File write failed: " + err.Error())
	}
}
func (s *Session) handleFileEnd() {
	s.fileMu.Lock()
	defer s.fileMu.Unlock()
	if s.incomingFile == nil {
		return
	}
	path := s.incomingPath
	remaining := s.incomingRemaining
	_ = s.incomingFile.Close()
	s.incomingFile = nil
	if remaining != 0 {
		_ = os.Remove(path)
		uiLog("Incomplete file discarded")
		return
	}
	uiLog("File saved to " + path)
}
func handleFileAskUI() {
	fileAskMu.Lock()
	if len(fileAskQueue) == 0 {
		fileAskMu.Unlock()
		return
	}
	req := fileAskQueue[0]
	fileAskQueue = fileAskQueue[1:]
	fileAskMu.Unlock()
	ans := messageBox("Incoming file", fmt.Sprintf("Receive %s (%d bytes)?\n\nIt will be saved under Downloads\\LCT Remote Assist.", req.name, req.size), MB_YESNO|MB_ICONQUESTION) == IDYES
	req.result <- ans
}
func uniquePath(path string) string {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return path
	}
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	for i := 1; i < 10000; i++ {
		p := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Stat(p); os.IsNotExist(err) {
			return p
		}
	}
	return base + "-" + strconv.FormatInt(time.Now().Unix(), 10) + ext
}
