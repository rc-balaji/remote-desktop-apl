package main

import (
	"strings"
	"testing"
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
