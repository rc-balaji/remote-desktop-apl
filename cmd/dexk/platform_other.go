//go:build !windows

package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type ScreenCapturer struct {
	maxW int
	tick int
}

func newScreenCapturer(maxW int) (*ScreenCapturer, error) { return &ScreenCapturer{maxW: maxW}, nil }
func (c *ScreenCapturer) Close()                          {}
func (c *ScreenCapturer) SetMaxWidth(maxW int) {
	if maxW >= 960 && maxW <= 3840 {
		c.maxW = maxW
	}
}
func (c *ScreenCapturer) CaptureJPEG(q int, previous uint64, force bool) ([]byte, int, int, uint64, bool, error) {
	c.tick++
	w, h := 1280, 720
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{R: 18, G: 25, B: 43, A: 255}}, image.Point{}, draw.Src)
	// Moving marker makes smoke tests produce frames.
	x := (c.tick * 8) % (w - 120)
	draw.Draw(img, image.Rect(x, 280, x+120, 400), &image.Uniform{C: color.RGBA{R: 91, G: 124, B: 250, A: 255}}, image.Point{}, draw.Src)
	var b bytes.Buffer
	_ = jpeg.Encode(&b, img, &jpeg.Options{Quality: q})
	return b.Bytes(), w, h, uint64(c.tick), true, nil
}
func screenWidth() int  { return 1280 }
func screenHeight() int { return 720 }
func networkAddresses() []NetworkAddress {
	addrs, _ := net.InterfaceAddrs()
	items := []NetworkAddress{}
	for _, a := range addrs {
		if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil && !ipn.IP.IsLoopback() {
			items = append(items, NetworkAddress{IP: ipn.IP.String(), Interface: "network", Primary: len(items) == 0, HasGateway: len(items) == 0, Description: "Active IPv4 adapter"})
		}
	}
	return items
}
func selectLocalIPv4(preferred string, items []NetworkAddress) string {
	for _, item := range items {
		if preferred != "" && item.IP == preferred {
			return item.IP
		}
	}
	for _, item := range items {
		if item.Primary {
			return item.IP
		}
	}
	if len(items) > 0 {
		return items[0].IP
	}
	return "127.0.0.1"
}
func localIPv4() string { return selectLocalIPv4("", networkAddresses()) }

func approveConnection(name, ip string, permissions PermissionSet) bool { return true }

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

func applyInput(e InputEvent) error {
	if e.Type == "" {
		return errors.New("missing type")
	}
	return nil
}

var clipText string

func setClipboardText(t string) error   { clipText = t; return nil }
func getClipboardText() (string, error) { return clipText, nil }
func appDataDirectory() string          { return filepath.Join(os.TempDir(), "Texiol", "Dexk") }
func incomingDirectory() string         { return filepath.Join(appDataDirectory(), "Received Files") }
func openAppWindow(url string) error {
	for _, cmd := range []string{"xdg-open", "open"} {
		if p, err := exec.LookPath(cmd); err == nil {
			return exec.Command(p, url).Start()
		}
	}
	return fmt.Errorf("open %s manually", url)
}

var _ = time.Now

func startCursorOverlay(provider func() []CursorVisual) {}
func openFolder(path string) error                      { return nil }
