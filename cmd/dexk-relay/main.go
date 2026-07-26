package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/texiol/dexk/internal/deviceid"
)

const (
	defaultAddr     = ":8787"
	deviceTTL       = 45 * time.Second
	requestTTL      = 90 * time.Second
	sessionTTL      = 2 * time.Hour
	maxMessageBytes = 16 << 20
)

//go:embed web/* web/assets/*
var webFiles embed.FS

type devicePresence struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Version   string      `json:"version"`
	PublicKey string      `json:"-"`
	LastSeen  time.Time   `json:"lastSeen"`
	Requests  chan string `json:"-"`
}

type connectRequest struct {
	ID                     string    `json:"id"`
	DeviceID               string    `json:"deviceId"`
	ClientName             string    `json:"clientName"`
	ClientType             string    `json:"clientType"`
	Quality                string    `json:"quality"`
	PIN                    string    `json:"-"`
	CreatedAt              time.Time `json:"createdAt"`
	Status                 string    `json:"status"`
	Reason                 string    `json:"reason,omitempty"`
	ControllerRequestToken string    `json:"-"`
	SessionID              string    `json:"sessionId,omitempty"`
	ControllerSessionToken string    `json:"-"`
	HostSessionToken       string    `json:"-"`
}

type relayMessage struct {
	Seq  uint64
	Type string
	Meta string
	Data []byte
	At   time.Time
}

type messageQueue struct {
	mu          sync.Mutex
	notify      chan struct{}
	fifo        []*relayMessage
	latestFrame *relayMessage
	seq         atomic.Uint64
}

func newMessageQueue() *messageQueue { return &messageQueue{notify: make(chan struct{})} }

func (q *messageQueue) push(kind, meta string, data []byte) uint64 {
	m := &relayMessage{Seq: q.seq.Add(1), Type: kind, Meta: meta, Data: append([]byte(nil), data...), At: time.Now()}
	q.mu.Lock()
	if kind == "frame" {
		q.latestFrame = m
	} else {
		if len(q.fifo) >= 64 {
			q.fifo = q.fifo[1:]
		}
		q.fifo = append(q.fifo, m)
	}
	close(q.notify)
	q.notify = make(chan struct{})
	q.mu.Unlock()
	return m.Seq
}

func (q *messageQueue) pop(ctx context.Context) (*relayMessage, error) {
	for {
		q.mu.Lock()
		if len(q.fifo) > 0 {
			m := q.fifo[0]
			q.fifo = q.fifo[1:]
			q.mu.Unlock()
			return m, nil
		}
		if q.latestFrame != nil {
			m := q.latestFrame
			q.latestFrame = nil
			q.mu.Unlock()
			return m, nil
		}
		ch := q.notify
		q.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ch:
		}
	}
}

type relaySession struct {
	ID              string
	DeviceID        string
	HostToken       string
	ControllerToken string
	ToHost          *messageQueue
	ToController    *messageQueue
	CreatedAt       time.Time
	LastActivity    atomic.Int64
}

func (s *relaySession) touch() { s.LastActivity.Store(time.Now().Unix()) }

type relayAttemptWindow struct {
	Started      time.Time
	Count        int
	BlockedUntil time.Time
}

type server struct {
	mu        sync.RWMutex
	devices   map[string]*devicePresence
	requests  map[string]*connectRequest
	sessions  map[string]*relaySession
	nonceSeen map[string]time.Time
	attempts  map[string]relayAttemptWindow
	publicURL string
}

func newServer(publicURL string) *server {
	s := &server{devices: map[string]*devicePresence{}, requests: map[string]*connectRequest{}, sessions: map[string]*relaySession{}, nonceSeen: map[string]time.Time{}, attempts: map[string]relayAttemptWindow{}, publicURL: strings.TrimRight(publicURL, "/")}
	go s.cleaner()
	return s
}

func token(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func jsonOut(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func (s *server) verifyHost(r *http.Request, body []byte) (string, error) {
	id := deviceid.Normalize(r.Header.Get("X-Dexk-Device-ID"))
	pub := r.Header.Get("X-Dexk-Public-Key")
	tsRaw := r.Header.Get("X-Dexk-Timestamp")
	nonce := r.Header.Get("X-Dexk-Nonce")
	sig := r.Header.Get("X-Dexk-Signature")
	if !deviceid.Validate(id) || pub == "" || nonce == "" || sig == "" {
		return "", errors.New("missing host authentication")
	}
	ts, err := strconv.ParseInt(tsRaw, 10, 64)
	if err != nil || time.Since(time.Unix(ts, 0)) > 2*time.Minute || time.Until(time.Unix(ts, 0)) > 2*time.Minute {
		return "", errors.New("stale host authentication")
	}
	nonceKey := id + ":" + nonce
	s.mu.Lock()
	if seen, ok := s.nonceSeen[nonceKey]; ok && time.Since(seen) < 5*time.Minute {
		s.mu.Unlock()
		return "", errors.New("replayed host authentication")
	}
	s.nonceSeen[nonceKey] = time.Now()
	s.mu.Unlock()
	canonical := strings.Join([]string{r.Method, r.URL.Path, tsRaw, nonce, base64.RawStdEncoding.EncodeToString(body)}, "\n")
	verifiedPub, err := deviceid.Verify(pub, sig, []byte(canonical))
	if err != nil {
		return "", err
	}
	if deviceid.DeviceIDFromPublicKey(verifiedPub) != id {
		return "", errors.New("device ID does not match public key")
	}
	return id, nil
}

func (s *server) hostAuth(next func(http.ResponseWriter, *http.Request, string, []byte)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, maxMessageBytes+1))
		if err != nil || len(body) > maxMessageBytes {
			http.Error(w, "invalid body", 400)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		id, err := s.verifyHost(r, body)
		if err != nil {
			http.Error(w, err.Error(), 401)
			return
		}
		next(w, r, id, body)
	}
}

func (s *server) register(w http.ResponseWriter, r *http.Request, id string, body []byte) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", 405)
		return
	}
	var req struct{ Name, Version, PublicKey string }
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid json", 400)
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		req.Name = "Windows PC"
	}
	if req.PublicKey == "" || req.PublicKey != r.Header.Get("X-Dexk-Public-Key") {
		http.Error(w, "public key mismatch", http.StatusUnauthorized)
		return
	}
	s.mu.Lock()
	d := s.devices[id]
	if d != nil && d.PublicKey != "" && d.PublicKey != req.PublicKey {
		s.mu.Unlock()
		http.Error(w, "device ID collision or identity mismatch", http.StatusConflict)
		return
	}
	if d == nil {
		d = &devicePresence{ID: id, Requests: make(chan string, 32)}
		s.devices[id] = d
	}
	d.Name = req.Name
	d.Version = req.Version
	d.PublicKey = req.PublicKey
	d.LastSeen = time.Now()
	s.mu.Unlock()
	jsonOut(w, 200, map[string]any{"ok": true, "deviceId": id, "heartbeatSeconds": 15, "publicUrl": s.publicURL})
}

func (s *server) heartbeat(w http.ResponseWriter, r *http.Request, id string, body []byte) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", 405)
		return
	}
	s.mu.Lock()
	d := s.devices[id]
	if d != nil {
		d.LastSeen = time.Now()
	}
	s.mu.Unlock()
	if d == nil {
		http.Error(w, "device not registered", 404)
		return
	}
	jsonOut(w, 200, map[string]any{"ok": true})
}

func (s *server) pollRequest(w http.ResponseWriter, r *http.Request, id string, body []byte) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", 405)
		return
	}
	s.mu.RLock()
	d := s.devices[id]
	s.mu.RUnlock()
	if d == nil {
		http.Error(w, "device not registered", 404)
		return
	}
	wait := 25 * time.Second
	ctx, cancel := context.WithTimeout(r.Context(), wait)
	defer cancel()
	select {
	case requestID := <-d.Requests:
		s.mu.RLock()
		req := s.requests[requestID]
		s.mu.RUnlock()
		if req == nil {
			jsonOut(w, 204, map[string]any{})
			return
		}
		jsonOut(w, 200, map[string]any{"requestId": req.ID, "clientName": req.ClientName, "clientType": req.ClientType, "quality": req.Quality, "pin": req.PIN, "createdAt": req.CreatedAt})
	case <-ctx.Done():
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *server) decideRequest(w http.ResponseWriter, r *http.Request, id string, body []byte) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", 405)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 5 {
		http.Error(w, "request id missing", 400)
		return
	}
	requestID := parts[3]
	var reqBody struct {
		Accept bool   `json:"accept"`
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(body, &reqBody); err != nil {
		http.Error(w, "invalid json", 400)
		return
	}
	s.mu.Lock()
	req := s.requests[requestID]
	if req == nil || req.DeviceID != id {
		s.mu.Unlock()
		http.Error(w, "request not found", 404)
		return
	}
	if time.Since(req.CreatedAt) > requestTTL {
		req.Status = "expired"
		s.mu.Unlock()
		http.Error(w, "request expired", 410)
		return
	}
	if !reqBody.Accept {
		req.Status = "declined"
		req.Reason = reqBody.Reason
		s.mu.Unlock()
		jsonOut(w, 200, map[string]any{"ok": true})
		return
	}
	sid := token(18)
	hostToken := token(24)
	controllerToken := token(24)
	sess := &relaySession{ID: sid, DeviceID: id, HostToken: hostToken, ControllerToken: controllerToken, ToHost: newMessageQueue(), ToController: newMessageQueue(), CreatedAt: time.Now()}
	sess.touch()
	s.sessions[sid] = sess
	req.Status = "accepted"
	req.SessionID = sid
	req.HostSessionToken = hostToken
	req.ControllerSessionToken = controllerToken
	s.mu.Unlock()
	jsonOut(w, 200, map[string]any{"ok": true, "sessionId": sid, "hostToken": hostToken})
}

func requestIP(r *http.Request) string {
	host := r.RemoteAddr
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); forwarded != "" {
		host = strings.TrimSpace(strings.Split(forwarded, ",")[0])
	} else if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return host
}

func (s *server) allowConnectAttempt(ip string) bool {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	w := s.attempts[ip]
	if now.Before(w.BlockedUntil) {
		return false
	}
	if w.Started.IsZero() || now.Sub(w.Started) > time.Minute {
		w = relayAttemptWindow{Started: now}
	}
	w.Count++
	if w.Count > 20 {
		w.BlockedUntil = now.Add(2 * time.Minute)
	}
	s.attempts[ip] = w
	return w.Count <= 20
}

func (s *server) connect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", 405)
		return
	}
	if !s.allowConnectAttempt(requestIP(r)) {
		http.Error(w, "too many connection attempts", http.StatusTooManyRequests)
		return
	}
	var req struct{ DeviceID, ClientName, ClientType, Quality, PIN string }
	if err := decodeJSON(r, &req); err != nil {
		http.Error(w, "invalid json", 400)
		return
	}
	req.DeviceID = deviceid.Normalize(req.DeviceID)
	if !deviceid.Validate(req.DeviceID) {
		http.Error(w, "invalid device ID", 400)
		return
	}
	s.mu.RLock()
	d := s.devices[req.DeviceID]
	online := d != nil && time.Since(d.LastSeen) < deviceTTL
	s.mu.RUnlock()
	if !online {
		http.Error(w, "device is offline", 404)
		return
	}
	if strings.TrimSpace(req.ClientName) == "" {
		req.ClientName = "Remote controller"
	}
	cr := &connectRequest{ID: token(18), DeviceID: req.DeviceID, ClientName: req.ClientName, ClientType: req.ClientType, Quality: req.Quality, PIN: req.PIN, CreatedAt: time.Now(), Status: "pending", ControllerRequestToken: token(24)}
	s.mu.Lock()
	s.requests[cr.ID] = cr
	s.mu.Unlock()
	select {
	case d.Requests <- cr.ID:
	default:
		http.Error(w, "device request queue is full", 503)
		return
	}
	jsonOut(w, 202, map[string]any{"requestId": cr.ID, "requestToken": cr.ControllerRequestToken, "status": "pending"})
}

func (s *server) connectStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", 405)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		http.Error(w, "request id missing", 400)
		return
	}
	requestID := parts[2]
	tok := r.URL.Query().Get("token")
	s.mu.RLock()
	req := s.requests[requestID]
	s.mu.RUnlock()
	if req == nil || tok == "" || tok != req.ControllerRequestToken {
		http.Error(w, "request not found", 404)
		return
	}
	out := map[string]any{"status": req.Status, "reason": req.Reason, "deviceId": req.DeviceID}
	if req.Status == "accepted" {
		out["sessionId"] = req.SessionID
		out["sessionToken"] = req.ControllerSessionToken
	}
	jsonOut(w, 200, out)
}

func (s *server) presence(w http.ResponseWriter, r *http.Request) {
	id := deviceid.Normalize(strings.TrimPrefix(r.URL.Path, "/v1/presence/"))
	if !deviceid.Validate(id) {
		http.Error(w, "invalid device ID", 400)
		return
	}
	s.mu.RLock()
	d := s.devices[id]
	s.mu.RUnlock()
	if d == nil {
		jsonOut(w, 200, map[string]any{"deviceId": id, "online": false})
		return
	}
	online := time.Since(d.LastSeen) < deviceTTL
	jsonOut(w, 200, map[string]any{"deviceId": id, "formattedId": deviceid.Format(id), "online": online, "name": d.Name, "version": d.Version, "lastSeen": d.LastSeen})
}

func (s *server) sessionAuth(r *http.Request, sess *relaySession, side string) bool {
	tok := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if tok == "" {
		tok = r.URL.Query().Get("token")
	}
	if side == "host" {
		return tok == sess.HostToken
	}
	return tok == sess.ControllerToken
}

func (s *server) sessionSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", 405)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		http.Error(w, "session id missing", 400)
		return
	}
	sid := parts[2]
	side := r.URL.Query().Get("side")
	s.mu.RLock()
	sess := s.sessions[sid]
	s.mu.RUnlock()
	if sess == nil || (side != "host" && side != "controller") || !s.sessionAuth(r, sess, side) {
		http.Error(w, "session not found", 404)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxMessageBytes+1))
	if err != nil || len(body) > maxMessageBytes {
		http.Error(w, "message too large", 413)
		return
	}
	kind := r.Header.Get("X-Dexk-Type")
	if kind == "" {
		kind = "json"
	}
	meta := r.Header.Get("X-Dexk-Meta")
	var seq uint64
	if side == "host" {
		seq = sess.ToController.push(kind, meta, body)
	} else {
		seq = sess.ToHost.push(kind, meta, body)
	}
	sess.touch()
	jsonOut(w, 200, map[string]any{"ok": true, "seq": seq})
}

func (s *server) sessionRecv(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", 405)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		http.Error(w, "session id missing", 400)
		return
	}
	sid := parts[2]
	side := r.URL.Query().Get("side")
	s.mu.RLock()
	sess := s.sessions[sid]
	s.mu.RUnlock()
	if sess == nil || (side != "host" && side != "controller") || !s.sessionAuth(r, sess, side) {
		http.Error(w, "session not found", 404)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	var q *messageQueue
	if side == "host" {
		q = sess.ToHost
	} else {
		q = sess.ToController
	}
	m, err := q.pop(ctx)
	if err != nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	sess.touch()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Dexk-Type", m.Type)
	w.Header().Set("X-Dexk-Meta", m.Meta)
	w.Header().Set("X-Dexk-Seq", strconv.FormatUint(m.Seq, 10))
	w.WriteHeader(200)
	_, _ = w.Write(m.Data)
}

func (s *server) sessionDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method", 405)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		http.Error(w, "session id missing", 400)
		return
	}
	sid := parts[2]
	side := r.URL.Query().Get("side")
	s.mu.Lock()
	sess := s.sessions[sid]
	if sess == nil || !s.sessionAuth(r, sess, side) {
		s.mu.Unlock()
		http.Error(w, "session not found", 404)
		return
	}
	delete(s.sessions, sid)
	s.mu.Unlock()
	jsonOut(w, 200, map[string]any{"ok": true})
}

func (s *server) connectPage(w http.ResponseWriter, r *http.Request) {
	id := deviceid.Normalize(strings.TrimPrefix(r.URL.Path, "/connect/"))
	if !deviceid.Validate(id) {
		http.Error(w, "invalid device ID", 400)
		return
	}
	b, err := webFiles.ReadFile("web/relay-remote.html")
	if err != nil {
		http.Error(w, "ui unavailable", 500)
		return
	}
	html := strings.ReplaceAll(string(b), "{{DEVICE_ID}}", id)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, html)
}

func (s *server) cleaner() {
	t := time.NewTicker(20 * time.Second)
	defer t.Stop()
	for range t.C {
		now := time.Now()
		s.mu.Lock()
		for k, v := range s.requests {
			if now.Sub(v.CreatedAt) > requestTTL {
				delete(s.requests, k)
			}
		}
		for k, v := range s.sessions {
			if now.Sub(v.CreatedAt) > sessionTTL || now.Sub(time.Unix(v.LastActivity.Load(), 0)) > 2*time.Minute {
				delete(s.sessions, k)
			}
		}
		for k, v := range s.nonceSeen {
			if now.Sub(v) > 5*time.Minute {
				delete(s.nonceSeen, k)
			}
		}
		for k, v := range s.attempts {
			if now.Sub(v.Started) > 10*time.Minute && now.After(v.BlockedUntil) {
				delete(s.attempts, k)
			}
		}
		s.mu.Unlock()
	}
}

func security(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
		origin := r.Header.Get("Origin")
		if origin != "" && (strings.HasPrefix(origin, "http://127.0.0.1:") || strings.HasPrefix(origin, "http://localhost:")) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization,X-Dexk-Type,X-Dexk-Meta,X-Dexk-Device-ID,X-Dexk-Public-Key,X-Dexk-Timestamp,X-Dexk-Nonce,X-Dexk-Signature")
			w.Header().Set("Access-Control-Allow-Methods", "GET,POST,DELETE,OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	addr := os.Getenv("DEXK_RELAY_ADDR")
	if addr == "" {
		addr = defaultAddr
	}
	publicURL := os.Getenv("DEXK_RELAY_PUBLIC_URL")
	if publicURL == "" {
		publicURL = "http://127.0.0.1" + addr
	}
	s := newServer(publicURL)
	mux := http.NewServeMux()
	assets, _ := fs.Sub(webFiles, "web/assets")
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(assets))))
	mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		b, err := webFiles.ReadFile("web/manifest.json")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/manifest+json")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(b)
	})
	mux.HandleFunc("/connect/", s.connectPage)
	mux.HandleFunc("/v1/host/register", s.hostAuth(s.register))
	mux.HandleFunc("/v1/host/heartbeat", s.hostAuth(s.heartbeat))
	mux.HandleFunc("/v1/host/requests", s.hostAuth(s.pollRequest))
	mux.HandleFunc("/v1/host/requests/", s.hostAuth(s.decideRequest))
	mux.HandleFunc("/v1/connect", s.connect)
	mux.HandleFunc("/v1/connect/", s.connectStatus)
	mux.HandleFunc("/v1/presence/", s.presence)
	mux.HandleFunc("/v1/session/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/send") {
			s.sessionSend(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/recv") {
			s.sessionRecv(w, r)
			return
		}
		if r.Method == http.MethodDelete {
			s.sessionDelete(w, r)
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, 200, map[string]any{"ok": true, "time": time.Now().UTC()})
	})
	srv := &http.Server{Addr: addr, Handler: security(mux), ReadHeaderTimeout: 8 * time.Second, ReadTimeout: 35 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 64 << 10}
	log.Printf("Dexk relay listening on %s public=%s", addr, publicURL)
	log.Fatal(srv.ListenAndServe())
}
