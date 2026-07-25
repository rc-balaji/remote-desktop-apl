//go:build windows

package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

const (
	mobilePort = 45901

	mobileHello        byte = 0x01
	mobileScreen       byte = 0x02
	mobilePointer      byte = 0x03
	mobileMouse        byte = 0x04
	mobileKey          byte = 0x05
	mobilePing         byte = 0x06
	mobilePong         byte = 0x07
	mobileCapabilities byte = 0x08
	mobileDisconnect   byte = 0x09
	mobileClipboardSet byte = 0x0A
	mobileClipboardGet byte = 0x0B
	mobileClipboardVal byte = 0x0C
	mobileFileStart    byte = 0x0D
	mobileFileChunk    byte = 0x0E
	mobileFileEnd      byte = 0x0F
	mobileHostCursor   byte = 0x10
	mobileText         byte = 0x12
	mobileQuality      byte = 0x13
)

var (
	mobileListenerMu sync.Mutex
	mobileListener   net.Listener
	mobileActiveMu   sync.Mutex
	mobileActive     *MobileSession
)

type mobileSecureConn struct {
	conn        net.Conn
	aead        cipher.AEAD
	sendPrefix  [4]byte
	recvPrefix  [4]byte
	sendCounter uint64
	recvCounter uint64
	sendMu      sync.Mutex
	recvMu      sync.Mutex
}

type mobileInput struct {
	X      int    `json:"x,omitempty"`
	Y      int    `json:"y,omitempty"`
	Button int    `json:"button,omitempty"`
	Down   bool   `json:"down,omitempty"`
	Wheel  int    `json:"wheel,omitempty"`
	Key    uint32 `json:"key,omitempty"`
}

type mobileHelloPayload struct {
	Version   string `json:"version"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Control   bool   `json:"control"`
	Clipboard bool   `json:"clipboard"`
	Files     bool   `json:"files"`
	Peer      string `json:"peer"`
}

type mobileCapabilitiesPayload struct {
	Control   bool `json:"control"`
	Clipboard bool `json:"clipboard"`
	Files     bool `json:"files"`
}

type mobileFileMeta struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type MobileSession struct {
	sc             *mobileSecureConn
	peer           string
	closed         atomic.Bool
	stop           chan struct{}
	allowControl   atomic.Bool
	allowClipboard atomic.Bool
	allowFiles     atomic.Bool
	quality        atomic.Int64
	fileMu         sync.Mutex
	incomingFile   *os.File
	incomingPath   string
	remaining      int64
}

func startMobileGateway() {
	mobileListenerMu.Lock()
	if mobileListener != nil {
		mobileListenerMu.Unlock()
		return
	}
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", mobilePort))
	if err != nil {
		mobileListenerMu.Unlock()
		uiLog("Mobile gateway could not start: " + err.Error())
		return
	}
	mobileListener = ln
	mobileListenerMu.Unlock()
	uiLog(fmt.Sprintf("Android controller gateway enabled on TCP %d", mobilePort))
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			if getActiveSession() != nil || getMobileSession() != nil {
				_ = conn.Close()
				uiLog("Rejected mobile connection because another session is active")
				continue
			}
			go acceptMobileSession(conn)
		}
	}()
}

func stopMobileGateway() {
	mobileListenerMu.Lock()
	if mobileListener != nil {
		_ = mobileListener.Close()
		mobileListener = nil
	}
	mobileListenerMu.Unlock()
	if s := getMobileSession(); s != nil {
		s.close("Receiver stopped")
	}
}

func getMobileSession() *MobileSession {
	mobileActiveMu.Lock()
	defer mobileActiveMu.Unlock()
	return mobileActive
}

func setMobileSession(s *MobileSession) bool {
	mobileActiveMu.Lock()
	defer mobileActiveMu.Unlock()
	if mobileActive != nil || getActiveSession() != nil {
		return false
	}
	mobileActive = s
	return true
}

func clearMobileSession(s *MobileSession) {
	mobileActiveMu.Lock()
	if mobileActive == s {
		mobileActive = nil
	}
	mobileActiveMu.Unlock()
}

func disconnectMobile(reason string) {
	if s := getMobileSession(); s != nil {
		go func(active *MobileSession) {
			_ = active.sc.conn.SetWriteDeadline(time.Now().Add(400 * time.Millisecond))
			_ = active.sc.Send(mobileDisconnect, []byte(reason))
			active.close(reason)
		}(s)
	}
}

func updateMobilePermissions(control, clipboard, files bool) {
	s := getMobileSession()
	if s == nil {
		return
	}
	s.allowControl.Store(control)
	s.allowClipboard.Store(clipboard)
	s.allowFiles.Store(files)
	b, _ := json.Marshal(mobileCapabilitiesPayload{Control: control, Clipboard: clipboard, Files: files})
	go func(active *MobileSession, payload []byte) { _ = active.sc.Send(mobileCapabilities, payload) }(s, b)
}

func acceptMobileSession(conn net.Conn) {
	peer := conn.RemoteAddr().String()
	pin, nextPIN := consumeAndRotateHostPIN()
	if pin == "" {
		_ = conn.Close()
		return
	}
	uiStateMu.RLock()
	address := hostAddressText
	uiStateMu.RUnlock()
	setHostIdentity(address, nextPIN)

	sc, err := mobileHostHandshake(conn, pin)
	if err != nil {
		_ = conn.Close()
		uiLog("Mobile authentication failed from " + peer + ": " + err.Error())
		return
	}
	if !requestVisibleApproval(
		"Incoming mobile remote-control request",
		"An Android device at "+peer+" authenticated with the one-time PIN.\n\nAllow this visible remote-control session?",
		"mobile session from "+peer,
	) {
		_ = sc.Send(mobileDisconnect, []byte("Host declined the session"))
		_ = conn.Close()
		return
	}

	s := &MobileSession{sc: sc, peer: peer, stop: make(chan struct{})}
	uiStateMu.RLock()
	s.allowControl.Store(allowControlSetting)
	s.allowClipboard.Store(allowClipboardSetting)
	s.allowFiles.Store(allowFilesSetting)
	uiStateMu.RUnlock()
	s.quality.Store(1)
	if !setMobileSession(s) {
		_ = sc.Send(mobileDisconnect, []byte("Another session became active"))
		_ = conn.Close()
		return
	}
	uiStatus("Android controller connected")
	uiLog("Secure Android controller session established with " + peer)
	w, h := screenSize()
	hello, _ := json.Marshal(mobileHelloPayload{
		Version: appVersion, Width: w, Height: h,
		Control: s.allowControl.Load(), Clipboard: s.allowClipboard.Load(), Files: s.allowFiles.Load(), Peer: peer,
	})
	_ = sc.Send(mobileHello, hello)
	go s.captureLoop()
	go s.receiveLoop()
}

func consumeAndRotateHostPIN() (string, string) {
	listenerMu.Lock()
	defer listenerMu.Unlock()
	pin := hostPIN
	if pin == "" {
		return "", ""
	}
	hostPIN = generatePIN()
	return pin, hostPIN
}

func (s *MobileSession) close(reason string) {
	if !s.closed.CompareAndSwap(false, true) {
		return
	}
	close(s.stop)
	_ = s.sc.conn.Close()
	s.fileMu.Lock()
	if s.incomingFile != nil {
		_ = s.incomingFile.Close()
		_ = os.Remove(s.incomingPath)
		s.incomingFile = nil
	}
	s.fileMu.Unlock()
	clearMobileSession(s)
	hideRemotePointer()
	uiStatus("Idle")
	uiLog("Android session ended: " + reason)
}

func (s *MobileSession) captureLoop() {
	capturer, err := newScreenCapturer(1600)
	if err != nil {
		s.close(err.Error())
		return
	}
	defer capturer.Close()
	lastHash := uint64(0)
	lastFull := time.Time{}
	lastX, lastY := -1, -1
	delay := 160 * time.Millisecond
	for {
		t := time.NewTimer(delay)
		select {
		case <-s.stop:
			t.Stop()
			return
		case <-t.C:
		}
		if x, y, ok := currentCursorPosition(); ok && (x != lastX || y != lastY) {
			lastX, lastY = x, y
			p := make([]byte, 8)
			binary.BigEndian.PutUint32(p[0:4], uint32(x))
			binary.BigEndian.PutUint32(p[4:8], uint32(y))
			_ = s.sc.Send(mobileHostCursor, p)
		}
		q := s.quality.Load()
		width, jpegQuality := 1280, 70
		switch q {
		case 0:
			width, jpegQuality = 960, 60
		case 2:
			width, jpegQuality = 1920, 78
		}
		if capturer.maxW != width {
			capturer.maxW = width
			_ = capturer.ensure()
			lastHash = 0
		}
		force := lastFull.IsZero() || time.Since(lastFull) > 1500*time.Millisecond
		started := time.Now()
		data, w, h, hash, changed, err := capturer.CaptureJPEG(jpegQuality, lastHash, force)
		if err != nil {
			delay = 350 * time.Millisecond
			continue
		}
		lastHash = hash
		if !changed {
			delay = 200 * time.Millisecond
			continue
		}
		lastFull = time.Now()
		payload := make([]byte, 8+len(data))
		binary.BigEndian.PutUint32(payload[0:4], uint32(w))
		binary.BigEndian.PutUint32(payload[4:8], uint32(h))
		copy(payload[8:], data)
		if err := s.sc.Send(mobileScreen, payload); err != nil {
			s.close(err.Error())
			return
		}
		elapsed := time.Since(started)
		if elapsed > 260*time.Millisecond {
			delay = 320 * time.Millisecond
		} else if elapsed > 150*time.Millisecond {
			delay = 220 * time.Millisecond
		} else {
			delay = 120 * time.Millisecond
		}
	}
}

func (s *MobileSession) receiveLoop() {
	for {
		typ, payload, err := s.sc.Recv()
		if err != nil {
			s.close(err.Error())
			return
		}
		switch typ {
		case mobilePointer, mobileMouse, mobileKey:
			var in mobileInput
			if json.Unmarshal(payload, &in) != nil {
				continue
			}
			if typ == mobilePointer {
				updateRemotePointer(in.X, in.Y, in.Down)
			} else if typ == mobileMouse && s.allowControl.Load() {
				injectMouse(Message{X: in.X, Y: in.Y, Button: in.Button, Down: in.Down, Wheel: in.Wheel})
			} else if typ == mobileKey && s.allowControl.Load() {
				injectKey(Message{Key: in.Key, Down: in.Down})
			}
		case mobileText:
			if s.allowControl.Load() {
				injectTextViaClipboard(string(payload))
			}
		case mobilePing:
			_ = s.sc.Send(mobilePong, payload)
		case mobileClipboardSet:
			if s.allowClipboard.Load() {
				_ = setClipboardText(string(payload))
			}
		case mobileClipboardGet:
			if s.allowClipboard.Load() {
				text, _ := getClipboardText()
				_ = s.sc.Send(mobileClipboardVal, []byte(text))
			}
		case mobileFileStart:
			s.mobileFileStart(payload)
		case mobileFileChunk:
			s.mobileFileChunk(payload)
		case mobileFileEnd:
			s.mobileFileEnd()
		case mobileQuality:
			if len(payload) > 0 && payload[0] <= 2 {
				s.quality.Store(int64(payload[0]))
			}
		case mobileDisconnect:
			s.close(string(payload))
			return
		}
	}
}

func injectTextViaClipboard(text string) {
	if text == "" {
		return
	}
	previous, _ := getClipboardText()
	_ = setClipboardText(text)
	pKeybdEvent.Call(uintptr(0x11), 0, 0, 0) // Ctrl down
	pKeybdEvent.Call(uintptr('V'), 0, 0, 0)
	pKeybdEvent.Call(uintptr('V'), 0, KEYEVENTF_KEYUP, 0)
	pKeybdEvent.Call(uintptr(0x11), 0, KEYEVENTF_KEYUP, 0)
	go func(old string) {
		time.Sleep(180 * time.Millisecond)
		_ = setClipboardText(old)
	}(previous)
}

func (s *MobileSession) mobileFileStart(payload []byte) {
	if !s.allowFiles.Load() {
		return
	}
	var meta mobileFileMeta
	if json.Unmarshal(payload, &meta) != nil || meta.Size < 0 || meta.Size > maxFileSize || filepath.Base(meta.Name) != meta.Name {
		return
	}
	req := &fileAskRequest{name: meta.Name, size: meta.Size, result: make(chan bool, 1)}
	fileAskMu.Lock()
	fileAskQueue = append(fileAskQueue, req)
	fileAskMu.Unlock()
	pPostMessageW.Call(uintptr(hwndMain), WM_APP_FILEASK, 0, 0)
	if !<-req.result {
		return
	}
	dir := filepath.Join(os.Getenv("USERPROFILE"), "Downloads", "LCT Remote Assist")
	_ = os.MkdirAll(dir, 0700)
	path := uniquePath(filepath.Join(dir, meta.Name))
	f, err := os.Create(path)
	if err != nil {
		return
	}
	s.fileMu.Lock()
	s.incomingFile = f
	s.incomingPath = path
	s.remaining = meta.Size
	s.fileMu.Unlock()
	uiLog("Receiving mobile upload " + meta.Name)
}

func (s *MobileSession) mobileFileChunk(payload []byte) {
	s.fileMu.Lock()
	defer s.fileMu.Unlock()
	if s.incomingFile == nil || int64(len(payload)) > s.remaining {
		return
	}
	n, err := s.incomingFile.Write(payload)
	s.remaining -= int64(n)
	if err != nil {
		_ = s.incomingFile.Close()
		_ = os.Remove(s.incomingPath)
		s.incomingFile = nil
	}
}

func (s *MobileSession) mobileFileEnd() {
	s.fileMu.Lock()
	defer s.fileMu.Unlock()
	if s.incomingFile == nil {
		return
	}
	path := s.incomingPath
	remaining := s.remaining
	_ = s.incomingFile.Close()
	s.incomingFile = nil
	if remaining != 0 {
		_ = os.Remove(path)
		uiLog("Incomplete mobile upload discarded")
		return
	}
	uiLog("Mobile upload saved to " + path)
}

func writeAll(conn net.Conn, data []byte) error {
	for len(data) > 0 {
		n, err := conn.Write(data)
		if err != nil {
			return err
		}
		if n <= 0 {
			return io.ErrUnexpectedEOF
		}
		data = data[n:]
	}
	return nil
}

func mobileHostHandshake(conn net.Conn, pin string) (*mobileSecureConn, error) {
	_ = conn.SetDeadline(time.Now().Add(12 * time.Second))
	curve := ecdh.P256()
	serverPrivate, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	serverNonce := make([]byte, 16)
	if _, err = rand.Read(salt); err != nil {
		return nil, err
	}
	if _, err = rand.Read(serverNonce); err != nil {
		return nil, err
	}
	header := make([]byte, 0, 6+16+16+65)
	header = append(header, []byte("LCTM1S")...)
	header = append(header, salt...)
	header = append(header, serverNonce...)
	header = append(header, serverPrivate.PublicKey().Bytes()...)
	if err = writeAll(conn, header); err != nil {
		return nil, err
	}
	clientPublicBytes := make([]byte, 65)
	clientNonce := make([]byte, 16)
	clientMAC := make([]byte, 32)
	if _, err = io.ReadFull(conn, clientPublicBytes); err != nil {
		return nil, err
	}
	if _, err = io.ReadFull(conn, clientNonce); err != nil {
		return nil, err
	}
	if _, err = io.ReadFull(conn, clientMAC); err != nil {
		return nil, err
	}
	clientPublic, err := curve.NewPublicKey(clientPublicBytes)
	if err != nil {
		return nil, errors.New("invalid mobile ECDH public key")
	}
	shared, err := serverPrivate.ECDH(clientPublic)
	if err != nil {
		return nil, err
	}
	keyHash := sha256.New()
	_, _ = keyHash.Write(shared)
	_, _ = keyHash.Write([]byte(pin))
	_, _ = keyHash.Write(salt)
	_, _ = keyHash.Write(serverNonce)
	_, _ = keyHash.Write(clientNonce)
	key := keyHash.Sum(nil)
	transcript := append(append(append(append([]byte{}, serverPrivate.PublicKey().Bytes()...), clientPublicBytes...), serverNonce...), clientNonce...)
	expected := mobileMAC(key, []byte("client"), transcript)
	if !hmac.Equal(clientMAC, expected) {
		return nil, errors.New("invalid PIN authentication")
	}
	serverMAC := mobileMAC(key, []byte("server"), transcript)
	if err = writeAll(conn, serverMAC); err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	sc := &mobileSecureConn{conn: conn, aead: aead}
	a := sha256.Sum256(append(append([]byte{}, key...), []byte("host-mobile-send")...))
	b := sha256.Sum256(append(append([]byte{}, key...), []byte("mobile-host-send")...))
	copy(sc.sendPrefix[:], a[:4])
	copy(sc.recvPrefix[:], b[:4])
	_ = conn.SetDeadline(time.Time{})
	return sc, nil
}

func mobileMAC(key []byte, parts ...[]byte) []byte {
	h := hmac.New(sha256.New, key)
	for _, p := range parts {
		_, _ = h.Write(p)
	}
	return h.Sum(nil)
}

func mobileNonce(prefix [4]byte, counter uint64) []byte {
	n := make([]byte, 12)
	copy(n, prefix[:])
	binary.BigEndian.PutUint64(n[4:], counter)
	return n
}

func (s *mobileSecureConn) Send(typ byte, payload []byte) error {
	s.sendMu.Lock()
	defer s.sendMu.Unlock()
	plain := make([]byte, 1+len(payload))
	plain[0] = typ
	copy(plain[1:], payload)
	n := mobileNonce(s.sendPrefix, s.sendCounter)
	s.sendCounter++
	ciphertext := s.aead.Seal(nil, n, plain, nil)
	if len(ciphertext) > 32*1024*1024 {
		return errors.New("mobile frame too large")
	}
	var length [4]byte
	binary.BigEndian.PutUint32(length[:], uint32(len(ciphertext)))
	if err := writeAll(s.conn, length[:]); err != nil {
		return err
	}
	return writeAll(s.conn, ciphertext)
}

func (s *mobileSecureConn) Recv() (byte, []byte, error) {
	s.recvMu.Lock()
	defer s.recvMu.Unlock()
	var length [4]byte
	if _, err := io.ReadFull(s.conn, length[:]); err != nil {
		return 0, nil, err
	}
	n := int(binary.BigEndian.Uint32(length[:]))
	if n <= s.aead.Overhead() || n > 32*1024*1024 {
		return 0, nil, errors.New("invalid mobile frame")
	}
	ciphertext := make([]byte, n)
	if _, err := io.ReadFull(s.conn, ciphertext); err != nil {
		return 0, nil, err
	}
	nonce := mobileNonce(s.recvPrefix, s.recvCounter)
	s.recvCounter++
	plain, err := s.aead.Open(nil, nonce, ciphertext, nil)
	if err != nil || len(plain) == 0 {
		return 0, nil, errors.New("mobile frame authentication failed")
	}
	return plain[0], plain[1:], nil
}
