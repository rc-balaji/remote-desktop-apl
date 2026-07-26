package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/texiol/dexk/internal/deviceid"
)

type RelayStatus struct {
	Enabled       bool      `json:"enabled"`
	URL           string    `json:"url"`
	Connected     bool      `json:"connected"`
	LastError     string    `json:"lastError,omitempty"`
	LastHeartbeat time.Time `json:"lastHeartbeat,omitempty"`
}

func (a *App) relayStatusSnapshot() RelayStatus {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.relayStatus
}

func (a *App) signedRelayRequest(ctx context.Context, method, rawURL string, body []byte) (*http.Request, error) {
	if a.identity == nil {
		return nil, errors.New("device identity unavailable")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := newToken(12)
	canonical := strings.Join([]string{method, u.Path, ts, nonce, base64.RawStdEncoding.EncodeToString(body)}, "\n")
	req, err := http.NewRequestWithContext(ctx, method, rawURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Dexk-Device-ID", a.identity.DeviceID)
	req.Header.Set("X-Dexk-Public-Key", deviceid.PublicKeyString(a.identity.PublicKey))
	req.Header.Set("X-Dexk-Timestamp", ts)
	req.Header.Set("X-Dexk-Nonce", nonce)
	req.Header.Set("X-Dexk-Signature", a.identity.Sign([]byte(canonical)))
	return req, nil
}

func (a *App) relayJSON(ctx context.Context, method, rawURL string, in, out any) error {
	var body []byte
	if in != nil {
		var err error
		body, err = json.Marshal(in)
		if err != nil {
			return err
		}
	}
	req, err := a.signedRelayRequest(ctx, method, rawURL, body)
	if err != nil {
		return err
	}
	resp, err := a.relayHTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("relay %s: %s", resp.Status, strings.TrimSpace(string(b)))
	}
	if out != nil && len(b) > 0 {
		return json.Unmarshal(b, out)
	}
	return nil
}

func (a *App) startRelayLoop() {
	go func() {
		for {
			select {
			case <-a.shutdown:
				return
			default:
			}
			a.mu.RLock()
			prefs := a.preferences
			a.mu.RUnlock()
			if !prefs.RelayEnabled {
				a.setRelayStatus(RelayStatus{Enabled: false, URL: prefs.RelayURL})
				time.Sleep(2 * time.Second)
				continue
			}
			base := strings.TrimRight(prefs.RelayURL, "/")
			if err := a.runRelayConnection(base); err != nil {
				a.setRelayStatus(RelayStatus{Enabled: true, URL: base, Connected: false, LastError: err.Error()})
				a.addLog("warning", "Relay disconnected: "+err.Error())
				time.Sleep(3 * time.Second)
			}
		}
	}()
}

func (a *App) setRelayStatus(s RelayStatus) { a.mu.Lock(); a.relayStatus = s; a.mu.Unlock() }

func (a *App) runRelayConnection(base string) error {
	host, _ := os.Hostname()
	var reg map[string]any
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	err := a.relayJSON(ctx, http.MethodPost, base+"/v1/host/register", map[string]any{"name": host, "version": appVersion, "publicKey": deviceid.PublicKeyString(a.identity.PublicKey)}, &reg)
	cancel()
	if err != nil {
		return err
	}
	a.setRelayStatus(RelayStatus{Enabled: true, URL: base, Connected: true, LastHeartbeat: time.Now()})
	a.addLog("success", "Connected to Dexk Relay as "+deviceid.Format(a.identity.DeviceID))
	heartbeatDone := make(chan error, 1)
	go func() {
		t := time.NewTicker(15 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-a.shutdown:
				heartbeatDone <- context.Canceled
				return
			case <-t.C:
				a.mu.RLock()
				p := a.preferences
				a.mu.RUnlock()
				if !p.RelayEnabled || strings.TrimRight(p.RelayURL, "/") != base {
					heartbeatDone <- errors.New("relay preference changed")
					return
				}
				ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
				err := a.relayJSON(ctx, http.MethodPost, base+"/v1/host/heartbeat", map[string]any{"at": time.Now().Unix()}, nil)
				cancel()
				if err != nil {
					heartbeatDone <- err
					return
				}
				a.setRelayStatus(RelayStatus{Enabled: true, URL: base, Connected: true, LastHeartbeat: time.Now()})
			}
		}
	}()
	for {
		select {
		case err := <-heartbeatDone:
			return err
		default:
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		req, err := a.signedRelayRequest(ctx, http.MethodGet, base+"/v1/host/requests", nil)
		if err != nil {
			cancel()
			return err
		}
		resp, err := a.relayHTTP.Do(req)
		if err != nil {
			cancel()
			return err
		}
		if resp.StatusCode == http.StatusNoContent {
			resp.Body.Close()
			cancel()
			continue
		}
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		cancel()
		if resp.StatusCode != 200 {
			return fmt.Errorf("relay request poll: %s %s", resp.Status, strings.TrimSpace(string(b)))
		}
		var cr struct {
			RequestID  string    `json:"requestId"`
			ClientName string    `json:"clientName"`
			ClientType string    `json:"clientType"`
			Quality    string    `json:"quality"`
			PIN        string    `json:"pin"`
			CreatedAt  time.Time `json:"createdAt"`
		}
		if err := json.Unmarshal(b, &cr); err != nil {
			return err
		}
		go a.handleRelayConnectRequest(base, cr.RequestID, cr.ClientName, cr.ClientType, cr.Quality, cr.PIN)
	}
}

func (a *App) handleRelayConnectRequest(base, requestID, name, clientType, quality, pin string) {
	if strings.TrimSpace(name) == "" {
		name = "Remote controller"
	}
	if clientType == "" {
		clientType = "relay"
	}
	if quality == "" {
		quality = "balanced"
	}
	a.rotatePINIfExpired()
	a.mu.RLock()
	active := a.active
	expected := a.pin
	expires := a.pinExpires
	perms := a.permissions
	count := len(a.sessions)
	a.mu.RUnlock()
	accept := active && time.Now().Before(expires) && pin == expected && count < maxSessions
	reason := ""
	if !active {
		reason = "host is not receiving"
	} else if time.Now().After(expires) {
		reason = "PIN expired"
	} else if pin != expected {
		reason = "incorrect PIN"
	} else if count >= maxSessions {
		reason = "host session limit reached"
	}
	if accept {
		accept = approveConnection(name, "Dexk Relay", perms)
		if !accept {
			reason = "host declined the request"
		}
	}
	decision := map[string]any{"accept": accept, "reason": reason}
	var response struct {
		SessionID string `json:"sessionId"`
		HostToken string `json:"hostToken"`
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	err := a.relayJSON(ctx, http.MethodPost, base+"/v1/host/requests/"+url.PathEscape(requestID)+"/decision", decision, &response)
	cancel()
	if err != nil {
		a.addLog("error", "Relay decision failed: "+err.Error())
		return
	}
	if !accept {
		return
	}
	localToken := newToken(32)
	localID := newToken(6)
	a.mu.RLock()
	index := len(a.sessions)
	a.mu.RUnlock()
	s := &Session{Token: localToken, ID: localID, Name: name, RemoteAddr: "relay:" + requestID, ConnectedAt: time.Now(), LastActivity: time.Now(), Quality: quality, ClientType: clientType, Mode: "pointer", CursorX: .5, CursorY: .5, CursorColor: cursorColor(index), CursorVisible: true, LastCursorAt: time.Now(), ExpiresAt: time.Now().Add(2 * time.Hour), RelaySessionID: response.SessionID}
	a.mu.Lock()
	a.sessions[localToken] = s
	a.pin = newPIN()
	a.pinExpires = time.Now().Add(pinLifetime)
	a.mu.Unlock()
	a.addLog("success", "Approved relay session: "+name+". PIN rotated.")
	go a.runRelaySession(base, response.SessionID, response.HostToken, localToken)
}

func encodeRelayMeta(v any) string {
	b, _ := json.Marshal(v)
	return base64.RawURLEncoding.EncodeToString(b)
}
func decodeRelayMeta(raw string, v any) error {
	b, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func (a *App) relaySessionSend(ctx context.Context, base, sid, hostToken, kind, meta string, body []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/session/"+url.PathEscape(sid)+"/send?side=host", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+hostToken)
	req.Header.Set("X-Dexk-Type", kind)
	if meta != "" {
		req.Header.Set("X-Dexk-Meta", meta)
	}
	resp, err := a.relayHTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		return fmt.Errorf("relay send: %s %s", resp.Status, strings.TrimSpace(string(b)))
	}
	return nil
}

func (a *App) runRelaySession(base, sid, hostToken, localToken string) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 3)
	go a.relayFrameSender(ctx, base, sid, hostToken, done)
	go a.relayStatusSender(ctx, base, sid, hostToken, localToken, done)
	go a.relayReceiver(ctx, base, sid, hostToken, localToken, done)
	err := <-done
	cancel()
	a.mu.Lock()
	a.releaseControlLocked(localToken)
	if s := a.sessions[localToken]; s != nil {
		delete(a.sessions, localToken)
	}
	a.mu.Unlock()
	if err != nil && !errors.Is(err, context.Canceled) {
		a.addLog("warning", "Relay session ended: "+err.Error())
	}
}

func (a *App) relayFrameSender(ctx context.Context, base, sid, hostToken string, done chan<- error) {
	var after uint64
	for {
		select {
		case <-ctx.Done():
			done <- ctx.Err()
			return
		default:
		}
		f := a.frameHub.Wait(after, 3*time.Second)
		if f == nil {
			continue
		}
		after = f.Seq
		meta := encodeRelayMeta(map[string]any{"width": f.Width, "height": f.Height, "seq": f.Seq, "captured": f.Captured.UnixMilli()})
		c, cancel := context.WithTimeout(ctx, 12*time.Second)
		err := a.relaySessionSend(c, base, sid, hostToken, "frame", meta, f.JPEG)
		cancel()
		if err != nil {
			done <- err
			return
		}
	}
}
func (a *App) relayStatusSender(ctx context.Context, base, sid, hostToken, localToken string, done chan<- error) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			done <- ctx.Err()
			return
		case <-t.C:
			a.mu.RLock()
			s := a.sessions[localToken]
			active := a.active
			perms := a.permissions
			owner := a.controlOwnerInfoLocked()
			a.mu.RUnlock()
			if s == nil {
				done <- errors.New("local session ended")
				return
			}
			payload, _ := json.Marshal(map[string]any{"active": active, "permissions": perms, "session": s, "participants": a.cursorSnapshot(), "controlOwner": owner, "captureFps": a.captureFPS.Load(), "captureMs": a.captureMS.Load()})
			c, cancel := context.WithTimeout(ctx, 8*time.Second)
			err := a.relaySessionSend(c, base, sid, hostToken, "status", "", payload)
			cancel()
			if err != nil {
				done <- err
				return
			}
		}
	}
}

func (a *App) relayReceiver(ctx context.Context, base, sid, hostToken, localToken string, done chan<- error) {
	for {
		select {
		case <-ctx.Done():
			done <- ctx.Err()
			return
		default:
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/session/"+url.PathEscape(sid)+"/recv?side=host&token="+url.QueryEscape(hostToken), nil)
		if err != nil {
			done <- err
			return
		}
		resp, err := a.relayHTTP.Do(req)
		if err != nil {
			done <- err
			return
		}
		if resp.StatusCode == 204 {
			resp.Body.Close()
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 20<<20))
		resp.Body.Close()
		if resp.StatusCode != 200 {
			done <- fmt.Errorf("relay receive: %s", resp.Status)
			return
		}
		kind := resp.Header.Get("X-Dexk-Type")
		meta := resp.Header.Get("X-Dexk-Meta")
		switch kind {
		case "input":
			var e InputEvent
			if json.Unmarshal(body, &e) == nil {
				if err := a.applySessionInput(localToken, e); err != nil {
					a.addLog("warning", "Relay input rejected: "+err.Error())
				}
			}
		case "mode":
			var m struct {
				Mode string `json:"mode"`
			}
			if json.Unmarshal(body, &m) == nil {
				if err := a.applySessionMode(localToken, m.Mode); err != nil {
					a.addLog("warning", "Relay mode rejected: "+err.Error())
				}
			}
		case "clipboard_set":
			var m struct {
				RequestID string `json:"requestId"`
				Text      string `json:"text"`
			}
			_ = json.Unmarshal(body, &m)
			err := a.setSessionClipboard(localToken, m.Text)
			a.sendRelayResult(ctx, base, sid, hostToken, "clipboard_result", m.RequestID, "", err)
		case "clipboard_get":
			var m struct {
				RequestID string `json:"requestId"`
			}
			_ = json.Unmarshal(body, &m)
			text, err := a.getSessionClipboard(localToken)
			a.sendRelayResult(ctx, base, sid, hostToken, "clipboard_result", m.RequestID, text, err)
		case "file":
			var m struct {
				RequestID string `json:"requestId"`
				Name      string `json:"name"`
				Size      int64  `json:"size"`
			}
			_ = decodeRelayMeta(meta, &m)
			err := a.saveRelayFile(localToken, m.Name, body)
			a.sendRelayResult(ctx, base, sid, hostToken, "file_result", m.RequestID, "", err)
		case "disconnect":
			done <- errors.New("controller disconnected")
			return
		}
	}
}

func (a *App) sendRelayResult(ctx context.Context, base, sid, hostToken, kind, requestID, text string, err error) {
	payload := map[string]any{"requestId": requestID, "text": text}
	if err != nil {
		payload["error"] = err.Error()
	}
	b, _ := json.Marshal(payload)
	c, cancel := context.WithTimeout(ctx, 8*time.Second)
	_ = a.relaySessionSend(c, base, sid, hostToken, kind, "", b)
	cancel()
}

func (a *App) applySessionMode(token, mode string) error {
	if mode != "pointer" && mode != "control" {
		return errors.New("invalid mode")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.sessions[token]
	if s == nil {
		return errors.New("session ended")
	}
	if mode == "control" {
		if !a.permissions.Control {
			return errors.New("remote control disabled by host")
		}
		if a.controlOwnerToken != "" && a.controlOwnerToken != token {
			return errors.New("control is in use by another participant")
		}
		a.controlOwnerToken = token
		s.ControlOwner = true
	} else {
		a.releaseControlLocked(token)
	}
	s.Mode = mode
	s.LastActivity = time.Now()
	s.LastCursorAt = time.Now()
	s.CursorVisible = true
	return nil
}
func (a *App) applySessionInput(token string, e InputEvent) error {
	if !a.allowInput(token) {
		return errors.New("input rate limit exceeded")
	}
	if err := validateInputEvent(e); err != nil {
		return err
	}
	cur := a.updateCursor(token, e)
	if cur == nil {
		return errors.New("session ended")
	}
	if cur.Mode == "pointer" {
		switch e.Type {
		case "move_abs", "move_rel", "pulse":
			return nil
		default:
			return errors.New("switch to Control mode for input")
		}
	}
	a.mu.RLock()
	allowed := a.permissions.Control && a.controlOwnerToken == token
	a.mu.RUnlock()
	if !allowed {
		return errors.New("control lease is not active")
	}
	if e.Type != "pulse" {
		return applyInput(e)
	}
	return nil
}
func (a *App) setSessionClipboard(token, text string) error {
	a.mu.RLock()
	allowed := a.permissions.Clipboard
	a.mu.RUnlock()
	if !allowed {
		return errors.New("clipboard disabled by host")
	}
	if len(text) > 1<<20 {
		return errors.New("clipboard too large")
	}
	return setClipboardText(text)
}
func (a *App) getSessionClipboard(token string) (string, error) {
	a.mu.RLock()
	allowed := a.permissions.Clipboard
	a.mu.RUnlock()
	if !allowed {
		return "", errors.New("clipboard disabled by host")
	}
	return getClipboardText()
}
func (a *App) saveRelayFile(token, name string, data []byte) error {
	a.mu.RLock()
	allowed := a.permissions.Files
	a.mu.RUnlock()
	if !allowed {
		return errors.New("file receiving disabled by host")
	}
	if len(data) > 16<<20 {
		return errors.New("relay file exceeds 16 MB")
	}
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	if name == "" || name == "." {
		name = "relay-file"
	}
	dir := incomingDirectory()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	path := filepath.Join(dir, name)
	if _, err := os.Stat(path); err == nil {
		ext := filepath.Ext(name)
		base := strings.TrimSuffix(name, ext)
		path = filepath.Join(dir, fmt.Sprintf("%s-%s%s", base, time.Now().Format("20060102-150405"), ext))
	}
	return os.WriteFile(path, data, 0600)
}
