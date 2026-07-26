package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPINFormat(t *testing.T) {
	for i := 0; i < 100; i++ {
		p := newPIN()
		if len(p) != 8 {
			t.Fatalf("PIN length = %d, want 8", len(p))
		}
		for _, r := range p {
			if r < '0' || r > '9' {
				t.Fatalf("PIN contains non-digit: %q", p)
			}
		}
	}
}

func TestNormalizeRemoteAddress(t *testing.T) {
	got, err := normalizeRemoteAddress("192.168.1.20")
	if err != nil {
		t.Fatal(err)
	}
	if got != "http://192.168.1.20:45911" {
		t.Fatalf("got %q", got)
	}
	if _, err := normalizeRemoteAddress("file:///tmp/x"); err == nil {
		t.Fatal("expected unsupported scheme error")
	}
}

func TestValidateInputEvent(t *testing.T) {
	valid := []InputEvent{
		{Type: "move_abs", X: .5, Y: .5},
		{Type: "move_rel", DX: 10, DY: -10},
		{Type: "button", Button: "left", Down: true},
		{Type: "wheel", Delta: 120},
		{Type: "hwheel", Delta: -120},
		{Type: "key", Key: 13, Down: true},
		{Type: "text", Text: "hello"},
		{Type: "pulse"},
	}
	for _, e := range valid {
		if err := validateInputEvent(e); err != nil {
			t.Fatalf("valid event %+v rejected: %v", e, err)
		}
	}
	invalid := []InputEvent{
		{Type: "move_abs", X: 1.1, Y: .5},
		{Type: "move_rel", DX: 6000},
		{Type: "button", Button: "side"},
		{Type: "wheel", Delta: 5000},
		{Type: "key", Key: 0},
		{Type: "text", Text: strings.Repeat("x", 4097)},
		{Type: "unknown"},
	}
	for _, e := range invalid {
		if err := validateInputEvent(e); err == nil {
			t.Fatalf("invalid event %+v accepted", e)
		}
	}
}

func TestGuidePointerIsIndependentFromControlLease(t *testing.T) {
	a := NewApp()
	a.permissions.Control = true
	a.sessions["guide"] = &Session{Token: "guide", ID: "g1", Name: "Guide", Mode: "pointer", CursorX: .2, CursorY: .3, CursorColor: "#6C7CFF", CursorVisible: true, LastCursorAt: time.Now()}
	a.sessions["owner"] = &Session{Token: "owner", ID: "o1", Name: "Owner", Mode: "control", ControlOwner: true, CursorX: .5, CursorY: .5, CursorColor: "#15B8A6", CursorVisible: true, LastCursorAt: time.Now()}
	a.controlOwnerToken = "owner"

	updated := a.updateCursor("guide", InputEvent{Type: "move_rel", DX: 100, DY: -50})
	if updated == nil || updated.Mode != "pointer" {
		t.Fatalf("guide pointer session was not preserved: %+v", updated)
	}
	if a.controlOwnerToken != "owner" {
		t.Fatalf("guide movement changed control owner: %q", a.controlOwnerToken)
	}

	visuals := a.cursorSnapshot()
	var guide, owner *CursorVisual
	for i := range visuals {
		v := &visuals[i]
		switch v.ID {
		case "g1":
			guide = v
		case "o1":
			owner = v
		}
	}
	if guide == nil || guide.SharedSystemCursor {
		t.Fatalf("guide pointer should be an independent overlay: %+v", guide)
	}
	if owner == nil || !owner.SharedSystemCursor {
		t.Fatalf("control owner should be represented as the shared system cursor: %+v", owner)
	}
}

func TestControlLeaseReleaseReturnsSessionToPointer(t *testing.T) {
	a := NewApp()
	a.sessions["owner"] = &Session{Token: "owner", ID: "o1", Name: "Owner", Mode: "control", ControlOwner: true}
	a.controlOwnerToken = "owner"
	a.releaseControlLocked("owner")
	if a.controlOwnerToken != "" {
		t.Fatalf("control lease was not released: %q", a.controlOwnerToken)
	}
	if got := a.sessions["owner"]; got.Mode != "pointer" || got.ControlOwner {
		t.Fatalf("session did not return to pointer mode: %+v", got)
	}
}

func TestControlOwnerOverlayHiddenByDefault(t *testing.T) {
	a := NewApp()
	a.permissions.PointerOverlay = true
	a.preferences.ShowControlHalo = false
	a.sessions["owner"] = &Session{Token: "owner", ID: "o1", Name: "Owner", Mode: "control", ControlOwner: true, CursorX: .5, CursorY: .5, CursorColor: "#15B8A6", CursorVisible: true, LastCursorAt: time.Now()}
	a.controlOwnerToken = "owner"
	visuals := a.cursorSnapshot()
	if len(visuals) != 1 || visuals[0].Visible {
		t.Fatalf("control-owner coloured overlay should be hidden by default: %+v", visuals)
	}
	a.preferences.ShowControlHalo = true
	visuals = a.cursorSnapshot()
	if len(visuals) != 1 || !visuals[0].Visible || !visuals[0].SharedSystemCursor {
		t.Fatalf("control-owner halo should be available as an explicit preference: %+v", visuals)
	}
}

func TestHostPreferencesNormalize(t *testing.T) {
	p := normalizeHostPreferences(HostPreferences{CaptureMaxWidth: 10, CaptureFPS: 100, JPEGQuality: 1, Theme: "bad", Accent: "bad"})
	if p.CaptureMaxWidth != 1920 || p.CaptureFPS != 10 || p.JPEGQuality != 78 || p.Theme != "midnight" || p.Accent != "violet" {
		t.Fatalf("unexpected defaults: %+v", p)
	}
}

func TestSelectLocalIPv4PrefersRoutedAdapter(t *testing.T) {
	items := []NetworkAddress{
		{IP: "192.168.56.1", Interface: "VirtualBox Host-Only", Virtual: true},
		{IP: "10.67.44.83", Interface: "Wi-Fi", Primary: true, HasGateway: true},
	}
	if got := selectLocalIPv4("", items); got != "10.67.44.83" {
		t.Fatalf("auto selection = %q", got)
	}
	if got := selectLocalIPv4("192.168.56.1", items); got != "192.168.56.1" {
		t.Fatalf("manual selection = %q", got)
	}
}

func TestAllowedRelayURL(t *testing.T) {
	valid := []string{"https://relay.example.com", "http://127.0.0.1:8787", "http://localhost:8787"}
	for _, value := range valid {
		if !isAllowedRelayURL(value) {
			t.Fatalf("expected relay URL to be accepted: %s", value)
		}
	}
	invalid := []string{"", "http://relay.example.com", "file:///tmp/relay", "javascript:alert(1)"}
	for _, value := range invalid {
		if isAllowedRelayURL(value) {
			t.Fatalf("expected relay URL to be rejected: %s", value)
		}
	}
}

func TestEmbeddedWebAssetsAreServed(t *testing.T) {
	a := NewApp()
	hostCases := map[string]string{
		"/styles.css":               "text/css",
		"/host.js":                  "text/javascript",
		"/assets/dexk-logo.svg":     "image/svg+xml",
		"/assets/dexk-icon-192.png": "image/png",
	}
	for path, contentType := range hostCases {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.RemoteAddr = "127.0.0.1:12345"
		rec := httptest.NewRecorder()
		a.hostMux().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("host %s status=%d body=%s", path, rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, contentType) {
			t.Fatalf("host %s content-type=%q", path, got)
		}
		if rec.Body.Len() == 0 {
			t.Fatalf("host %s returned an empty body", path)
		}
	}

	remoteCases := map[string]string{
		"/styles.css":               "text/css",
		"/remote.js":                "text/javascript",
		"/manifest.json":            "application/manifest+json",
		"/assets/dexk-logo.svg":     "image/svg+xml",
		"/assets/dexk-icon-192.png": "image/png",
	}
	for path, contentType := range remoteCases {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		a.remoteMux().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("remote %s status=%d body=%s", path, rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, contentType) {
			t.Fatalf("remote %s content-type=%q", path, got)
		}
		if rec.Body.Len() == 0 {
			t.Fatalf("remote %s returned an empty body", path)
		}
	}
}
