package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/texiol/dexk/internal/deviceid"
)

func TestMessageQueueKeepsLatestFrame(t *testing.T) {
	q := newMessageQueue()
	q.push("frame", "one", []byte("1"))
	q.push("frame", "two", []byte("2"))
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	m, err := q.pop(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if m.Type != "frame" || string(m.Data) != "2" || m.Meta != "two" {
		t.Fatalf("unexpected frame: %#v", m)
	}
}

func TestSessionSendAndReceiveRoutes(t *testing.T) {
	s := newServer("http://relay.test")
	session := &relaySession{
		ID: "session-id", DeviceID: "123", HostToken: "host-token", ControllerToken: "controller-token",
		ToHost: newMessageQueue(), ToController: newMessageQueue(), CreatedAt: time.Now(),
	}
	session.touch()
	s.sessions[session.ID] = session

	send := httptest.NewRequest(http.MethodPost, "/v1/session/session-id/send?side=controller", strings.NewReader("hello"))
	send.Header.Set("Authorization", "Bearer controller-token")
	send.Header.Set("X-Dexk-Type", "status")
	sendRec := httptest.NewRecorder()
	s.sessionSend(sendRec, send)
	if sendRec.Code != http.StatusOK {
		t.Fatalf("send status=%d body=%s", sendRec.Code, sendRec.Body.String())
	}

	recv := httptest.NewRequest(http.MethodGet, "/v1/session/session-id/recv?side=host&token=host-token", nil)
	recvRec := httptest.NewRecorder()
	s.sessionRecv(recvRec, recv)
	if recvRec.Code != http.StatusOK {
		t.Fatalf("recv status=%d body=%s", recvRec.Code, recvRec.Body.String())
	}
	if got := recvRec.Header().Get("X-Dexk-Type"); got != "status" {
		t.Fatalf("type=%q", got)
	}
	if got := recvRec.Body.String(); got != "hello" {
		t.Fatalf("body=%q", got)
	}
}

func TestSessionRejectsWrongToken(t *testing.T) {
	s := newServer("http://relay.test")
	session := &relaySession{ID: "session-id", HostToken: "host-token", ControllerToken: "controller-token", ToHost: newMessageQueue(), ToController: newMessageQueue(), CreatedAt: time.Now()}
	session.touch()
	s.sessions[session.ID] = session
	req := httptest.NewRequest(http.MethodPost, "/v1/session/session-id/send?side=controller", strings.NewReader("hello"))
	req.Header.Set("Authorization", "Bearer wrong")
	rec := httptest.NewRecorder()
	s.sessionSend(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestSignedRegistrationAndPresence(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := deviceid.DeviceIDFromPublicKey(pub)
	s := newServer("http://relay.test")
	body, _ := json.Marshal(map[string]string{"name": "Test PC", "version": "1.2.0", "publicKey": deviceid.PublicKeyString(pub)})
	req := httptest.NewRequest(http.MethodPost, "/v1/host/register", bytes.NewReader(body))
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := "nonce-123"
	canonical := strings.Join([]string{req.Method, req.URL.Path, ts, nonce, base64.RawStdEncoding.EncodeToString(body)}, "\n")
	req.Header.Set("X-Dexk-Device-ID", id)
	req.Header.Set("X-Dexk-Public-Key", deviceid.PublicKeyString(pub))
	req.Header.Set("X-Dexk-Timestamp", ts)
	req.Header.Set("X-Dexk-Nonce", nonce)
	req.Header.Set("X-Dexk-Signature", base64.RawStdEncoding.EncodeToString(ed25519.Sign(priv, []byte(canonical))))
	rec := httptest.NewRecorder()
	s.hostAuth(s.register)(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("register status=%d body=%s", rec.Code, rec.Body.String())
	}

	presenceReq := httptest.NewRequest(http.MethodGet, "/v1/presence/"+id, nil)
	presenceRec := httptest.NewRecorder()
	s.presence(presenceRec, presenceReq)
	if presenceRec.Code != http.StatusOK || !strings.Contains(presenceRec.Body.String(), `"online":true`) {
		t.Fatalf("presence status=%d body=%s", presenceRec.Code, presenceRec.Body.String())
	}
}
