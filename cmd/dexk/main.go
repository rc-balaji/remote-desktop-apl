package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/texiol/dexk/internal/deviceid"
)

const (
	appName       = "Texiol's Dexk"
	appVersion    = "1.2.0"
	hostUIPort    = 45910
	remotePort    = 45911
	maxUploadSize = 100 << 20
	pinLifetime   = 5 * time.Minute
	maxSessions   = 4
)

var (
	buildCommit     = "development"
	buildTime       = "unknown"
	buildChannel    = "unsigned-evaluation"
	buildSigned     = "false"
	defaultRelayURL = "https://relay.dexk.example"
)

//go:embed web/*
var webFiles embed.FS

type PermissionSet struct {
	Control        bool `json:"control"`
	Clipboard      bool `json:"clipboard"`
	Files          bool `json:"files"`
	PointerOverlay bool `json:"pointerOverlay"`
}

type Session struct {
	Token          string    `json:"-"`
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	RemoteAddr     string    `json:"remoteAddress"`
	ConnectedAt    time.Time `json:"connectedAt"`
	LastActivity   time.Time `json:"lastActivity"`
	Quality        string    `json:"quality"`
	ClientType     string    `json:"clientType"`
	Mode           string    `json:"mode"`
	CursorX        float64   `json:"cursorX"`
	CursorY        float64   `json:"cursorY"`
	CursorColor    string    `json:"cursorColor"`
	CursorVisible  bool      `json:"cursorVisible"`
	CursorPulse    int64     `json:"cursorPulse"`
	LastCursorAt   time.Time `json:"lastCursorAt"`
	ExpiresAt      time.Time `json:"expiresAt"`
	InputWindow    time.Time `json:"-"`
	InputCount     int       `json:"-"`
	ControlOwner   bool      `json:"controlOwner"`
	RelaySessionID string    `json:"relaySessionId,omitempty"`
}

type CursorVisual struct {
	ID                 string  `json:"id"`
	Label              string  `json:"label"`
	Color              string  `json:"color"`
	X                  float64 `json:"x"`
	Y                  float64 `json:"y"`
	Mode               string  `json:"mode"`
	Visible            bool    `json:"visible"`
	Pulse              int64   `json:"pulse"`
	SharedSystemCursor bool    `json:"sharedSystemCursor"`
}

type LogEntry struct {
	Time    time.Time `json:"time"`
	Level   string    `json:"level"`
	Message string    `json:"message"`
}

type Frame struct {
	Seq      uint64
	Width    int
	Height   int
	JPEG     []byte
	Captured time.Time
}

type FrameHub struct {
	mu    sync.Mutex
	frame *Frame
	wait  chan struct{}
}

func NewFrameHub() *FrameHub { return &FrameHub{wait: make(chan struct{})} }

func (h *FrameHub) Publish(f *Frame) {
	h.mu.Lock()
	h.frame = f
	close(h.wait)
	h.wait = make(chan struct{})
	h.mu.Unlock()
}

func (h *FrameHub) Wait(after uint64, timeout time.Duration) *Frame {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	for {
		h.mu.Lock()
		f := h.frame
		ch := h.wait
		if f != nil && f.Seq > after {
			out := &Frame{Seq: f.Seq, Width: f.Width, Height: f.Height, JPEG: f.JPEG, Captured: f.Captured}
			h.mu.Unlock()
			return out
		}
		h.mu.Unlock()
		select {
		case <-ch:
		case <-deadline.C:
			return nil
		}
	}
}

type attemptWindow struct {
	Started      time.Time
	Count        int
	BlockedUntil time.Time
}

type App struct {
	mu                sync.RWMutex
	active            bool
	pin               string
	pinExpires        time.Time
	adminToken        string
	deviceID          string
	permissions       PermissionSet
	preferences       HostPreferences
	sessions          map[string]*Session
	controlOwnerToken string
	logs              []LogEntry
	attempts          map[string]attemptWindow
	frameHub          *FrameHub
	frameSeq          atomic.Uint64
	captureFPS        atomic.Int64
	captureMS         atomic.Int64
	dropped           atomic.Uint64
	startedAt         time.Time
	shutdown          chan struct{}
	shutdownOnce      sync.Once
	identity          *deviceid.Identity
	relayHTTP         *http.Client
	relayStatus       RelayStatus
}

func NewApp() *App {
	identity, identityErr := deviceid.LoadOrCreate(filepath.Join(appDataDirectory(), "device_identity.json"))
	if identityErr != nil {
		log.Printf("device identity: %v", identityErr)
	}
	id := "000000000000"
	if identity != nil {
		id = identity.DeviceID
	}
	a := &App{
		pin:         newPIN(),
		pinExpires:  time.Now().Add(pinLifetime),
		adminToken:  newToken(32),
		deviceID:    id,
		permissions: PermissionSet{Control: false, Clipboard: false, Files: false, PointerOverlay: true},
		preferences: loadHostPreferences(),
		sessions:    map[string]*Session{},
		attempts:    map[string]attemptWindow{},
		frameHub:    NewFrameHub(),
		startedAt:   time.Now(),
		shutdown:    make(chan struct{}),
		identity:    identity,
		relayHTTP:   &http.Client{Timeout: 35 * time.Second},
	}
	a.addLog("info", "Secure engine started. Receiving is paused; control, clipboard, and files default to OFF.")
	if identityErr != nil {
		a.addLog("error", "Persistent device identity could not be loaded: "+identityErr.Error())
	}
	return a
}

func newPIN() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	n := uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
	return fmt.Sprintf("%08d", n%100_000_000)
}

func newToken(bytesN int) string {
	b := make([]byte, bytesN)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

var cursorPalette = []string{"#6C7CFF", "#15B8A6", "#F59E0B", "#EC4899", "#8B5CF6", "#06B6D4", "#F97316", "#22C55E"}

func cursorColor(index int) string {
	if index < 0 {
		index = -index
	}
	return cursorPalette[index%len(cursorPalette)]
}

func (a *App) cursorSnapshot() []CursorVisual {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if !a.permissions.PointerOverlay {
		return nil
	}
	now := time.Now()
	out := make([]CursorVisual, 0, len(a.sessions))
	for token, s := range a.sessions {
		visible := s.CursorVisible && now.Sub(s.LastCursorAt) < 12*time.Second
		shared := s.Mode == "control" && a.controlOwnerToken == token
		// Windows exposes one native system cursor. Guide pointers are independent overlays.
		// In Control mode the participant owns the native cursor; hide the coloured
		// overlay by default so it never appears glued to or pulling the system cursor.
		if shared && !a.preferences.ShowControlHalo {
			visible = false
		}
		out = append(out, CursorVisual{ID: s.ID, Label: s.Name, Color: s.CursorColor, X: s.CursorX, Y: s.CursorY, Mode: s.Mode, Visible: visible, Pulse: s.CursorPulse, SharedSystemCursor: shared})
	}
	return out
}

func (a *App) releaseControlLocked(token string) {
	if token == "" || a.controlOwnerToken != token {
		return
	}
	a.controlOwnerToken = ""
	if session := a.sessions[token]; session != nil {
		session.ControlOwner = false
		session.Mode = "pointer"
	}
}

func (a *App) controlOwnerInfoLocked() map[string]any {
	if a.controlOwnerToken == "" {
		return map[string]any{"active": false}
	}
	if s := a.sessions[a.controlOwnerToken]; s != nil {
		return map[string]any{"active": true, "sessionId": s.ID, "name": s.Name}
	}
	return map[string]any{"active": false}
}

func (a *App) updateCursor(sessionToken string, e InputEvent) *Session {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.sessions[sessionToken]
	if s == nil {
		return nil
	}
	s.LastActivity = time.Now()
	s.LastCursorAt = time.Now()
	s.CursorVisible = true
	switch e.Type {
	case "move_abs":
		s.CursorX = clamp01(e.X)
		s.CursorY = clamp01(e.Y)
	case "move_rel":
		s.CursorX = clamp01(s.CursorX + float64(e.DX)/float64(maxInt(1, screenWidth())))
		s.CursorY = clamp01(s.CursorY + float64(e.DY)/float64(maxInt(1, screenHeight())))
	case "pulse":
		s.CursorPulse = time.Now().UnixMilli()
	}
	copySession := *s
	return &copySession
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func isAllowedRelayURL(raw string) bool {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	if raw == "" {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	host := u.Hostname()
	return u.Scheme == "http" && (host == "127.0.0.1" || host == "localhost" || host == "::1")
}

func normalizeRemoteAddress(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("remote address is required")
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return "", errors.New("invalid remote address")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("only http or https addresses are supported")
	}
	if u.Port() == "" {
		u.Host = net.JoinHostPort(u.Hostname(), strconv.Itoa(remotePort))
	}
	u.Path = "/"
	u.RawQuery = ""
	u.Fragment = ""
	return strings.TrimRight(u.String(), "/"), nil
}

func (a *App) requestShutdown() {
	a.shutdownOnce.Do(func() { close(a.shutdown) })
}

func (a *App) rotatePINIfExpired() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.active && (a.pinExpires.IsZero() || time.Now().After(a.pinExpires)) {
		a.pin = newPIN()
		a.pinExpires = time.Now().Add(pinLifetime)
		a.logs = append(a.logs, LogEntry{Time: time.Now(), Level: "security", Message: "One-time PIN rotated after expiry."})
	}
}

func (a *App) allowInput(token string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.sessions[token]
	if s == nil {
		return false
	}
	now := time.Now()
	if s.InputWindow.IsZero() || now.Sub(s.InputWindow) >= time.Second {
		s.InputWindow = now
		s.InputCount = 0
	}
	s.InputCount++
	return s.InputCount <= 240
}

func (a *App) addLog(level, message string) {
	a.mu.Lock()
	a.logs = append(a.logs, LogEntry{Time: time.Now(), Level: level, Message: message})
	if len(a.logs) > 250 {
		a.logs = append([]LogEntry(nil), a.logs[len(a.logs)-250:]...)
	}
	a.mu.Unlock()
	log.Printf("[%s] %s", level, message)
}

func (a *App) sessionCount() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return len(a.sessions)
}

func (a *App) startCaptureLoop() {
	go func() {
		a.mu.RLock()
		prefs := a.preferences
		a.mu.RUnlock()
		capturer, err := newScreenCapturer(prefs.CaptureMaxWidth)
		if err != nil {
			a.addLog("error", "Screen capture initialization failed: "+err.Error())
			return
		}
		defer capturer.Close()
		var previous uint64
		var fpsCount int64
		fpsWindow := time.Now()
		for {
			select {
			case <-a.shutdown:
				return
			default:
			}
			a.mu.RLock()
			active := a.active
			sessions := len(a.sessions)
			prefs = normalizeHostPreferences(a.preferences)
			quality := prefs.JPEGQuality
			targetFPS := prefs.CaptureFPS
			allDataSaver := sessions > 0
			for _, session := range a.sessions {
				switch session.Quality {
				case "high":
					quality = minInt(95, prefs.JPEGQuality+8)
					targetFPS = minInt(30, prefs.CaptureFPS+3)
					allDataSaver = false
				case "balanced":
					allDataSaver = false
				}
			}
			if allDataSaver {
				quality = maxInt(45, prefs.JPEGQuality-12)
				targetFPS = maxInt(3, prefs.CaptureFPS-3)
			}
			a.mu.RUnlock()
			capturer.SetMaxWidth(prefs.CaptureMaxWidth)
			if !active || sessions == 0 {
				time.Sleep(250 * time.Millisecond)
				previous = 0
				continue
			}
			target := time.Second / time.Duration(maxInt(1, targetFPS))
			started := time.Now()
			data, w, h, hash, changed, err := capturer.CaptureJPEG(quality, previous, time.Since(fpsWindow) > 2*time.Second)
			elapsed := time.Since(started)
			a.captureMS.Store(elapsed.Milliseconds())
			if err != nil {
				a.addLog("error", "Screen capture failed: "+err.Error())
				time.Sleep(time.Second)
				continue
			}
			previous = hash
			if changed && len(data) > 0 {
				seq := a.frameSeq.Add(1)
				a.frameHub.Publish(&Frame{Seq: seq, Width: w, Height: h, JPEG: data, Captured: time.Now()})
				fpsCount++
			}
			if time.Since(fpsWindow) >= time.Second {
				a.captureFPS.Store(fpsCount)
				fpsCount = 0
				fpsWindow = time.Now()
			}
			if elapsed < target {
				time.Sleep(target - elapsed)
			}
		}
	}()
}

func (a *App) startSessionCleaner() {
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-a.shutdown:
				return
			case <-ticker.C:
				cutoff := time.Now().Add(-2 * time.Minute)
				a.mu.Lock()
				for token, s := range a.sessions {
					if s.LastActivity.Before(cutoff) || (!s.ExpiresAt.IsZero() && time.Now().After(s.ExpiresAt)) {
						a.releaseControlLocked(token)
						delete(a.sessions, token)
						a.logs = append(a.logs, LogEntry{Time: time.Now(), Level: "info", Message: "Expired inactive session: " + s.Name})
					}
				}
				a.mu.Unlock()
			}
		}
	}()
}

func (a *App) statusPayload() map[string]any {
	a.rotatePINIfExpired()
	a.mu.RLock()
	sessions := make([]Session, 0, len(a.sessions))
	for _, s := range a.sessions {
		sessions = append(sessions, *s)
	}
	logs := append([]LogEntry(nil), a.logs...)
	active, pin, pinExpires, perms := a.active, a.pin, a.pinExpires, a.permissions
	controlOwner := map[string]any{"active": false}
	if a.controlOwnerToken != "" {
		if owner := a.sessions[a.controlOwnerToken]; owner != nil {
			controlOwner = map[string]any{"active": true, "sessionId": owner.ID, "name": owner.Name}
		}
	}
	a.mu.RUnlock()
	a.mu.RLock()
	prefs := normalizeHostPreferences(a.preferences)
	a.mu.RUnlock()
	addresses := networkAddresses()
	ip := selectLocalIPv4(prefs.PreferredIP, addresses)
	directAddress := fmt.Sprintf("http://%s:%d", ip, remotePort)
	relay := a.relayStatusSnapshot()
	relayPairURL := ""
	pairMode := "direct"
	if relay.Connected {
		relayPairURL = relay.URL
		pairMode = "relay"
	}
	pairURI := fmt.Sprintf("dexk://pair?v=2&mode=%s&id=%s&r=%s&a=%s&p=%s&e=%d&target=windows", url.QueryEscape(pairMode), url.QueryEscape(a.deviceID), url.QueryEscape(relayPairURL), url.QueryEscape(directAddress), url.QueryEscape(pin), pinExpires.Unix())
	return map[string]any{
		"appName": appName, "version": appVersion, "active": active,
		"deviceId": a.deviceID, "formattedDeviceId": deviceid.Format(a.deviceID), "pin": pin, "pinExpiresAt": pinExpires,
		"directAddress": directAddress, "pairURI": pairURI,
		"selectedIp": ip, "networkAddresses": addresses, "preferences": prefs, "relay": relay,
		"permissions": perms, "sessions": sessions, "logs": logs, "controlOwner": controlOwner,
		"captureFps": a.captureFPS.Load(), "captureMs": a.captureMS.Load(),
		"frameSequence": a.frameSeq.Load(), "droppedFrames": a.dropped.Load(),
		"uptimeSeconds":     int64(time.Since(a.startedAt).Seconds()),
		"receivedDirectory": incomingDirectory(),
		"build":             map[string]any{"commit": buildCommit, "time": buildTime, "channel": buildChannel, "codeSigned": buildSigned == "true"},
		"security":          map[string]any{"consentRequired": true, "unattendedAccess": false, "autoStart": false, "controlDefault": false, "fileDefault": false, "pinLifetimeSeconds": int(pinLifetime.Seconds())},
	}
}

func jsonResponse(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func decodeJSON(r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func isLoopbackRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func loopbackOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackRequest(r) {
			http.Error(w, "local access only", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func (a *App) allowAttempt(ip string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	aw := a.attempts[ip]
	if now.Before(aw.BlockedUntil) {
		return false
	}
	if aw.Started.IsZero() || now.Sub(aw.Started) > 5*time.Minute {
		aw = attemptWindow{Started: now}
	}
	aw.Count++
	if aw.Count > 5 {
		aw.BlockedUntil = now.Add(5 * time.Minute)
	}
	a.attempts[ip] = aw
	return aw.Count <= 5
}

func (a *App) authenticate(r *http.Request) (*Session, error) {
	token := r.Header.Get("X-Session-Token")
	if token == "" {
		token = r.URL.Query().Get("token")
	}
	if token == "" {
		return nil, errors.New("missing session token")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.sessions[token]
	if s == nil {
		return nil, errors.New("invalid or expired session")
	}
	s.LastActivity = time.Now()
	copySession := *s
	return &copySession, nil
}

func validateInputEvent(e InputEvent) error {
	switch e.Type {
	case "move_abs":
		if e.X < 0 || e.X > 1 || e.Y < 0 || e.Y > 1 {
			return errors.New("absolute coordinates out of range")
		}
	case "move_rel":
		if e.DX < -5000 || e.DX > 5000 || e.DY < -5000 || e.DY > 5000 {
			return errors.New("relative movement out of range")
		}
	case "button":
		if e.Button != "left" && e.Button != "right" && e.Button != "middle" {
			return errors.New("unknown mouse button")
		}
	case "wheel", "hwheel":
		if e.Delta < -2400 || e.Delta > 2400 {
			return errors.New("scroll delta out of range")
		}
	case "key":
		if e.Key == 0 || e.Key > 255 {
			return errors.New("key code out of range")
		}
	case "text":
		if len(e.Text) == 0 || len(e.Text) > 4096 {
			return errors.New("text input size out of range")
		}
	case "pulse":
	default:
		return errors.New("unknown input event")
	}
	return nil
}

func (a *App) setAdminCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: "Dexk-Admin", Value: a.adminToken, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 86400})
}

func (a *App) adminOnly(next http.HandlerFunc) http.HandlerFunc {
	return loopbackOnly(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("Dexk-Admin")
		if err != nil || c.Value != a.adminToken {
			http.Error(w, "admin session required", http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			origin := r.Header.Get("Origin")
			expected := fmt.Sprintf("http://127.0.0.1:%d", hostUIPort)
			if origin != "" && origin != expected {
				http.Error(w, "origin rejected", http.StatusForbidden)
				return
			}
		}
		next(w, r)
	})
}

func (a *App) hostMux() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(webFiles, "web/assets")
	files := http.FileServer(http.FS(sub))
	mux.Handle("/assets/", http.StripPrefix("/assets/", files))
	mux.HandleFunc("/styles.css", loopbackOnly(func(w http.ResponseWriter, r *http.Request) {
		serveEmbedded(w, "web/styles.css", "text/css; charset=utf-8")
	}))
	mux.HandleFunc("/host.js", loopbackOnly(func(w http.ResponseWriter, r *http.Request) {
		serveEmbedded(w, "web/host.js", "text/javascript; charset=utf-8")
	}))
	mux.HandleFunc("/host", loopbackOnly(func(w http.ResponseWriter, r *http.Request) {
		a.setAdminCookie(w)
		serveEmbedded(w, "web/host.html", "text/html; charset=utf-8")
	}))
	mux.HandleFunc("/", loopbackOnly(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/host", http.StatusTemporaryRedirect)
	}))
	mux.HandleFunc("/api/host/status", a.adminOnly(func(w http.ResponseWriter, r *http.Request) { jsonResponse(w, 200, a.statusPayload()) }))
	mux.HandleFunc("/api/host/pair-qr.svg", a.adminOnly(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		status := a.statusPayload()
		active, _ := status["active"].(bool)
		if !active {
			http.Error(w, "start receiving to generate a pairing QR", http.StatusConflict)
			return
		}
		payload, _ := status["pairURI"].(string)
		svg, err := pairQRSVG(payload)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Disposition", "inline; filename=remote-pairing.svg")
		if r.Method == http.MethodGet {
			_, _ = io.WriteString(w, svg)
		}
	}))
	mux.HandleFunc("/api/host/start", a.adminOnly(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		a.mu.Lock()
		a.active = true
		a.pin = newPIN()
		a.pinExpires = time.Now().Add(pinLifetime)
		a.mu.Unlock()
		a.addLog("success", "Receiving started. A new one-time PIN was generated.")
		jsonResponse(w, 200, a.statusPayload())
	}))
	mux.HandleFunc("/api/host/stop", a.adminOnly(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		a.mu.Lock()
		a.active = false
		a.controlOwnerToken = ""
		a.sessions = map[string]*Session{}
		a.pin = newPIN()
		a.pinExpires = time.Now().Add(pinLifetime)
		a.mu.Unlock()
		a.addLog("info", "Receiving stopped and all sessions were closed.")
		jsonResponse(w, 200, a.statusPayload())
	}))
	mux.HandleFunc("/api/host/preferences", a.adminOnly(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			a.mu.RLock()
			p := a.preferences
			a.mu.RUnlock()
			jsonResponse(w, 200, normalizeHostPreferences(p))
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		var p HostPreferences
		if err := decodeJSON(r, &p); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		p = normalizeHostPreferences(p)
		if p.PreferredIP != "" {
			valid := false
			for _, address := range networkAddresses() {
				if address.IP == p.PreferredIP {
					valid = true
					break
				}
			}
			if !valid {
				http.Error(w, "selected network address is not active", 400)
				return
			}
		}
		if err := saveHostPreferences(p); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		a.mu.Lock()
		a.preferences = p
		a.mu.Unlock()
		a.addLog("info", fmt.Sprintf("Preferences updated: adapter=%s width=%d fps=%d quality=%d theme=%s accent=%s", p.PreferredIP, p.CaptureMaxWidth, p.CaptureFPS, p.JPEGQuality, p.Theme, p.Accent))
		jsonResponse(w, 200, a.statusPayload())
	}))
	mux.HandleFunc("/api/host/permissions", a.adminOnly(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		var p PermissionSet
		if err := decodeJSON(r, &p); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		a.mu.Lock()
		a.permissions = p
		if !p.Control {
			if a.controlOwnerToken != "" {
				a.releaseControlLocked(a.controlOwnerToken)
			}
			for _, session := range a.sessions {
				session.Mode = "pointer"
				session.ControlOwner = false
			}
		}
		a.mu.Unlock()
		a.addLog("info", fmt.Sprintf("Permissions updated: control=%v clipboard=%v files=%v", p.Control, p.Clipboard, p.Files))
		jsonResponse(w, 200, map[string]any{"ok": true})
	}))
	mux.HandleFunc("/api/host/disconnect", a.adminOnly(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		var req struct {
			ID string `json:"id"`
		}
		if err := decodeJSON(r, &req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		a.mu.Lock()
		for token, s := range a.sessions {
			if s.ID == req.ID {
				a.releaseControlLocked(token)
				delete(a.sessions, token)
				a.logs = append(a.logs, LogEntry{Time: time.Now(), Level: "info", Message: "Disconnected session: " + s.Name})
			}
		}
		a.mu.Unlock()
		jsonResponse(w, 200, map[string]any{"ok": true})
	}))
	mux.HandleFunc("/api/host/presence", a.adminOnly(func(w http.ResponseWriter, r *http.Request) {
		id := deviceid.Normalize(r.URL.Query().Get("id"))
		if !deviceid.Validate(id) {
			http.Error(w, "invalid device ID", 400)
			return
		}
		a.mu.RLock()
		relayURL := strings.TrimRight(a.preferences.RelayURL, "/")
		a.mu.RUnlock()
		if relayURL == "" {
			http.Error(w, "relay is not configured", 409)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
		defer cancel()
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, relayURL+"/v1/presence/"+id, nil)
		resp, err := a.relayHTTP.Do(req)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, io.LimitReader(resp.Body, 1<<20))
	}))
	mux.HandleFunc("/api/host/open-controller", a.adminOnly(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		var req struct {
			Address  string `json:"address"`
			Name     string `json:"name"`
			Quality  string `json:"quality"`
			PIN      string `json:"pin"`
			RelayURL string `json:"relayUrl,omitempty"`
		}
		if err := decodeJSON(r, &req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		rawTarget := strings.TrimSpace(req.Address)
		var address string
		if id := deviceid.Normalize(rawTarget); deviceid.Validate(id) && len(id) == 12 {
			a.mu.RLock()
			relayURL := strings.TrimRight(a.preferences.RelayURL, "/")
			a.mu.RUnlock()
			if strings.TrimSpace(req.RelayURL) != "" {
				relayURL = strings.TrimRight(strings.TrimSpace(req.RelayURL), "/")
			}
			if !isAllowedRelayURL(relayURL) {
				http.Error(w, "configure a valid HTTPS Dexk Relay URL to connect by Device ID", 409)
				return
			}
			address = relayURL + "/connect/" + id
		} else {
			var err error
			address, err = normalizeRemoteAddress(rawTarget)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
		}
		if strings.TrimSpace(req.Name) == "" {
			req.Name = "Windows desktop"
		}
		if req.Quality == "" {
			req.Quality = "balanced"
		}
		u, _ := url.Parse(address)
		q := u.Query()
		q.Set("client", "desktop")
		q.Set("name", req.Name)
		q.Set("quality", req.Quality)
		if strings.TrimSpace(req.PIN) != "" {
			q.Set("pairPin", strings.TrimSpace(req.PIN))
			q.Set("autoPair", "1")
		}
		u.RawQuery = q.Encode()
		if err := openAppWindow(u.String()); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		a.addLog("info", "Opened PC-to-PC controller for "+address)
		jsonResponse(w, 200, map[string]any{"ok": true, "address": address})
	}))
	mux.HandleFunc("/api/host/open-received-folder", a.adminOnly(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		dir := incomingDirectory()
		if err := os.MkdirAll(dir, 0755); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if err := openFolder(dir); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		jsonResponse(w, 200, map[string]any{"ok": true})
	}))
	mux.HandleFunc("/api/host/shutdown", a.adminOnly(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		jsonResponse(w, 200, map[string]any{"ok": true})
		go func() { time.Sleep(250 * time.Millisecond); a.requestShutdown() }()
	}))
	return recoverMiddleware(securityHeaders(mux))
}

func serveEmbedded(w http.ResponseWriter, name, contentType string) {
	b, err := webFiles.ReadFile(name)
	if err != nil {
		http.Error(w, "asset unavailable", 500)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(b)
}

func (a *App) remoteMux() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(webFiles, "web/assets")
	files := http.FileServer(http.FS(sub))
	mux.Handle("/assets/", http.StripPrefix("/assets/", files))
	mux.HandleFunc("/styles.css", func(w http.ResponseWriter, r *http.Request) {
		serveEmbedded(w, "web/styles.css", "text/css; charset=utf-8")
	})
	mux.HandleFunc("/remote.js", func(w http.ResponseWriter, r *http.Request) {
		serveEmbedded(w, "web/remote.js", "text/javascript; charset=utf-8")
	})
	mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		serveEmbedded(w, "web/manifest.json", "application/manifest+json")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		serveEmbedded(w, "web/remote.html", "text/html; charset=utf-8")
	})
	mux.HandleFunc("/api/remote/hello", func(w http.ResponseWriter, r *http.Request) {
		a.rotatePINIfExpired()
		a.mu.RLock()
		active := a.active
		perms := a.permissions
		a.mu.RUnlock()
		jsonResponse(w, 200, map[string]any{"active": active, "permissions": perms, "deviceId": a.deviceID, "version": appVersion})
	})
	mux.HandleFunc("/api/remote/connect", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		ip := clientIP(r)
		if !a.allowAttempt(ip) {
			http.Error(w, "too many attempts; wait five minutes", 429)
			return
		}
		var req struct {
			PIN        string `json:"pin"`
			Name       string `json:"name"`
			Quality    string `json:"quality"`
			ClientType string `json:"clientType"`
		}
		if err := decodeJSON(r, &req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" {
			req.Name = "Remote browser"
		}
		if len(req.Name) > 60 {
			req.Name = req.Name[:60]
		}
		a.rotatePINIfExpired()
		a.mu.RLock()
		active, pin, pinExpires := a.active, a.pin, a.pinExpires
		perms := a.permissions
		sessionCount := len(a.sessions)
		a.mu.RUnlock()
		if !active {
			http.Error(w, "host is not receiving", 409)
			return
		}
		if time.Now().After(pinExpires) {
			http.Error(w, "PIN expired; request a new PIN", 401)
			return
		}
		if sessionCount >= maxSessions {
			http.Error(w, "host session limit reached", 429)
			return
		}
		if req.PIN != pin {
			a.addLog("warning", "Rejected incorrect PIN attempt from "+ip)
			http.Error(w, "incorrect PIN", 401)
			return
		}
		if !approveConnection(req.Name, ip, perms) {
			a.addLog("warning", "Host declined connection from "+req.Name+" ("+ip+")")
			http.Error(w, "host declined the request", 403)
			return
		}
		token := newToken(32)
		id := newToken(6)
		a.mu.RLock()
		index := len(a.sessions)
		a.mu.RUnlock()
		if req.ClientType == "" {
			req.ClientType = "browser"
		}
		s := &Session{Token: token, ID: id, Name: req.Name, RemoteAddr: ip, ConnectedAt: time.Now(), LastActivity: time.Now(), Quality: req.Quality, ClientType: req.ClientType, Mode: "pointer", CursorX: .5, CursorY: .5, CursorColor: cursorColor(index), CursorVisible: true, LastCursorAt: time.Now(), ExpiresAt: time.Now().Add(2 * time.Hour)}
		a.mu.Lock()
		a.sessions[token] = s
		a.pin = newPIN()
		a.pinExpires = time.Now().Add(pinLifetime)
		a.mu.Unlock()
		a.addLog("success", "Approved remote session: "+req.Name+" from "+ip+". The one-time PIN was rotated.")
		jsonResponse(w, 200, map[string]any{"token": token, "sessionId": id, "permissions": perms, "screenWidth": screenWidth(), "screenHeight": screenHeight(), "mode": s.Mode, "cursorColor": s.CursorColor})
	})
	mux.HandleFunc("/api/remote/status", func(w http.ResponseWriter, r *http.Request) {
		s, err := a.authenticate(r)
		if err != nil {
			http.Error(w, err.Error(), 401)
			return
		}
		a.mu.RLock()
		active, perms := a.active, a.permissions
		controlOwner := map[string]any{"active": false}
		if a.controlOwnerToken != "" {
			if owner := a.sessions[a.controlOwnerToken]; owner != nil {
				controlOwner = map[string]any{"active": true, "sessionId": owner.ID, "name": owner.Name}
			}
		}
		a.mu.RUnlock()
		jsonResponse(w, 200, map[string]any{"active": active, "permissions": perms, "session": s, "participants": a.cursorSnapshot(), "controlOwner": controlOwner, "frameSequence": a.frameSeq.Load(), "captureFps": a.captureFPS.Load(), "captureMs": a.captureMS.Load()})
	})
	mux.HandleFunc("/api/remote/mode", func(w http.ResponseWriter, r *http.Request) {
		s, err := a.authenticate(r)
		if err != nil {
			http.Error(w, err.Error(), 401)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		var req struct {
			Mode string `json:"mode"`
		}
		if err := decodeJSON(r, &req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if req.Mode != "pointer" && req.Mode != "control" {
			http.Error(w, "invalid mode", 400)
			return
		}
		a.mu.Lock()
		cur := a.sessions[s.Token]
		if cur == nil {
			a.mu.Unlock()
			http.Error(w, "session ended", 401)
			return
		}
		if req.Mode == "control" {
			if !a.permissions.Control {
				a.mu.Unlock()
				http.Error(w, "remote control disabled by host", 403)
				return
			}
			if a.controlOwnerToken != "" && a.controlOwnerToken != s.Token {
				ownerName := "another participant"
				if owner := a.sessions[a.controlOwnerToken]; owner != nil {
					ownerName = owner.Name
				}
				a.mu.Unlock()
				http.Error(w, "control is currently in use by "+ownerName, 409)
				return
			}
			a.controlOwnerToken = s.Token
			cur.ControlOwner = true
		} else {
			a.releaseControlLocked(s.Token)
		}
		cur.Mode = req.Mode
		cur.LastActivity = time.Now()
		cur.LastCursorAt = time.Now()
		cur.CursorVisible = true
		a.mu.Unlock()
		a.addLog("info", cur.Name+" switched to "+req.Mode+" mode")
		jsonResponse(w, 200, map[string]any{"ok": true, "mode": req.Mode})
	})
	mux.HandleFunc("/api/remote/frame", func(w http.ResponseWriter, r *http.Request) {
		_, err := a.authenticate(r)
		if err != nil {
			http.Error(w, err.Error(), 401)
			return
		}
		after, _ := strconv.ParseUint(r.URL.Query().Get("after"), 10, 64)
		f := a.frameHub.Wait(after, 3*time.Second)
		if f == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		w.Header().Set("X-Frame-Seq", strconv.FormatUint(f.Seq, 10))
		w.Header().Set("X-Frame-Width", strconv.Itoa(f.Width))
		w.Header().Set("X-Frame-Height", strconv.Itoa(f.Height))
		w.Header().Set("X-Frame-Time", strconv.FormatInt(f.Captured.UnixMilli(), 10))
		_, _ = w.Write(f.JPEG)
	})
	mux.HandleFunc("/api/remote/input", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		s, err := a.authenticate(r)
		if err != nil {
			http.Error(w, err.Error(), 401)
			return
		}
		if !a.allowInput(s.Token) {
			http.Error(w, "input rate limit exceeded", 429)
			return
		}
		var e InputEvent
		if err := decodeJSON(r, &e); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if err := validateInputEvent(e); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		cur := a.updateCursor(s.Token, e)
		if cur == nil {
			http.Error(w, "session ended", 401)
			return
		}
		if cur.Mode == "pointer" {
			switch e.Type {
			case "move_abs", "move_rel", "pulse", "button":
				jsonResponse(w, 200, map[string]any{"ok": true, "pointerOnly": true})
				return
			default:
				http.Error(w, "switch to Control mode for keyboard, wheel, or text input", 409)
				return
			}
		}
		a.mu.RLock()
		allowed := a.permissions.Control && a.controlOwnerToken == s.Token
		a.mu.RUnlock()
		if !allowed {
			http.Error(w, "control lease is not active", 409)
			return
		}
		if e.Type != "pulse" {
			if err := applyInput(e); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
		}
		jsonResponse(w, 200, map[string]any{"ok": true})
	})
	mux.HandleFunc("/api/remote/clipboard", func(w http.ResponseWriter, r *http.Request) {
		_, err := a.authenticate(r)
		if err != nil {
			http.Error(w, err.Error(), 401)
			return
		}
		a.mu.RLock()
		allowed := a.permissions.Clipboard
		a.mu.RUnlock()
		if !allowed {
			http.Error(w, "clipboard disabled by host", 403)
			return
		}
		switch r.Method {
		case http.MethodGet:
			text, err := getClipboardText()
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			jsonResponse(w, 200, map[string]any{"text": text})
		case http.MethodPost:
			var req struct {
				Text string `json:"text"`
			}
			if err := decodeJSON(r, &req); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			if len(req.Text) > 1<<20 {
				http.Error(w, "clipboard too large", 413)
				return
			}
			if err := setClipboardText(req.Text); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			a.addLog("info", "Remote clipboard text received")
			jsonResponse(w, 200, map[string]any{"ok": true})
		default:
			http.Error(w, "method", 405)
		}
	})
	mux.HandleFunc("/api/remote/upload", func(w http.ResponseWriter, r *http.Request) {
		s, err := a.authenticate(r)
		if err != nil {
			http.Error(w, err.Error(), 401)
			return
		}
		a.mu.RLock()
		allowed := a.permissions.Files
		a.mu.RUnlock()
		if !allowed {
			http.Error(w, "file receiving disabled by host", 403)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "method", 405)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize+1<<20)
		if err := r.ParseMultipartForm(maxUploadSize); err != nil {
			http.Error(w, "file too large or invalid upload", 400)
			return
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "file missing", 400)
			return
		}
		defer file.Close()
		path, err := saveIncomingFile(header, file)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		a.addLog("success", fmt.Sprintf("Received file from %s: %s", s.Name, filepath.Base(path)))
		jsonResponse(w, 200, map[string]any{"ok": true, "filename": filepath.Base(path)})
	})
	mux.HandleFunc("/api/remote/disconnect", func(w http.ResponseWriter, r *http.Request) {
		s, err := a.authenticate(r)
		if err != nil {
			http.Error(w, err.Error(), 401)
			return
		}
		token := r.Header.Get("X-Session-Token")
		if token == "" {
			token = r.URL.Query().Get("token")
		}
		a.mu.Lock()
		a.releaseControlLocked(token)
		delete(a.sessions, token)
		a.mu.Unlock()
		a.addLog("info", "Remote session disconnected: "+s.Name)
		jsonResponse(w, 200, map[string]any{"ok": true})
	})
	return recoverMiddleware(securityHeaders(mux))
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				log.Printf("recovered HTTP panic: %v", v)
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if strings.Contains(r.Host, fmt.Sprintf(":%d", hostUIPort)) {
			w.Header().Set("Permissions-Policy", "camera=(self), microphone=(), geolocation=(), payment=(), usb=()")
		} else {
			w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob: data:; style-src 'self'; script-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Server", "")
		next.ServeHTTP(w, r)
	})
}

func saveIncomingFile(header *multipart.FileHeader, src multipart.File) (string, error) {
	name := filepath.Base(strings.ReplaceAll(header.Filename, "\\", "/"))
	if name == "." || name == "" {
		name = "received-file"
	}
	dir := incomingDirectory()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	if _, err := os.Stat(path); err == nil {
		ext := filepath.Ext(name)
		base := strings.TrimSuffix(name, ext)
		path = filepath.Join(dir, fmt.Sprintf("%s-%s%s", base, time.Now().Format("20060102-150405"), ext))
	}
	tmp, err := os.CreateTemp(dir, ".dexk-upload-*.part")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	n, copyErr := io.Copy(tmp, io.LimitReader(src, maxUploadSize+1))
	syncErr := tmp.Sync()
	closeErr := tmp.Close()
	if copyErr != nil {
		return "", copyErr
	}
	if syncErr != nil {
		return "", syncErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	if n > maxUploadSize {
		return "", errors.New("file exceeds 100 MB limit")
	}
	if err := os.Rename(tmpName, path); err != nil {
		return "", err
	}
	return path, nil
}

func setupLogging() {
	dir := appDataDirectory()
	_ = os.MkdirAll(dir, 0755)
	path := filepath.Join(dir, "engine.log")
	if info, err := os.Stat(path); err == nil && info.Size() > 5<<20 {
		_ = os.Remove(path + ".1")
		_ = os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err == nil {
		log.SetOutput(f)
	}
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds | log.LUTC)
}

func main() {
	setupLogging()
	app := NewApp()
	startCursorOverlay(app.cursorSnapshot)
	localLn, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", hostUIPort))
	if err != nil {
		// An existing instance is likely running.
		_ = openAppWindow(fmt.Sprintf("http://127.0.0.1:%d/host", hostUIPort))
		return
	}
	remoteLn, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", remotePort))
	if err != nil {
		log.Fatalf("remote listener: %v", err)
	}
	app.startCaptureLoop()
	app.startSessionCleaner()
	app.startRelayLoop()
	localServer := &http.Server{Handler: app.hostMux(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 64 << 10}
	remoteServer := &http.Server{Handler: app.remoteMux(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 64 << 10}
	go func() {
		if err := localServer.Serve(localLn); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("host server: %v", err)
		}
	}()
	go func() {
		if err := remoteServer.Serve(remoteLn); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("remote server: %v", err)
		}
	}()
	time.Sleep(250 * time.Millisecond)
	if err := openAppWindow(fmt.Sprintf("http://127.0.0.1:%d/host", hostUIPort)); err != nil {
		log.Printf("open app window: %v", err)
	}
	<-app.shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = localServer.Shutdown(ctx)
	_ = remoteServer.Shutdown(ctx)
	app.addLog("info", "Engine shutdown completed.")
}
