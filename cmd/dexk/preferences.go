package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type HostPreferences struct {
	PreferredIP     string `json:"preferredIp"`
	CaptureMaxWidth int    `json:"captureMaxWidth"`
	CaptureFPS      int    `json:"captureFps"`
	JPEGQuality     int    `json:"jpegQuality"`
	ShowControlHalo bool   `json:"showControlHalo"`
	Theme           string `json:"theme"`
	Accent          string `json:"accent"`
	RelayEnabled    bool   `json:"relayEnabled"`
	RelayURL        string `json:"relayUrl"`
}

type NetworkAddress struct {
	IP          string `json:"ip"`
	Interface   string `json:"interface"`
	Primary     bool   `json:"primary"`
	Virtual     bool   `json:"virtual"`
	HasGateway  bool   `json:"hasGateway"`
	Description string `json:"description"`
}

func defaultHostPreferences() HostPreferences {
	relayURL := strings.TrimRight(strings.TrimSpace(os.Getenv("DEXK_RELAY_PUBLIC_URL")), "/")
	if relayURL == "" {
		relayURL = strings.TrimRight(strings.TrimSpace(defaultRelayURL), "/")
	}
	return HostPreferences{
		CaptureMaxWidth: 1920,
		CaptureFPS:      10,
		JPEGQuality:     78,
		ShowControlHalo: false,
		Theme:           "midnight",
		Accent:          "violet",
		RelayEnabled:    false,
		RelayURL:        relayURL,
	}
}

func normalizeHostPreferences(p HostPreferences) HostPreferences {
	d := defaultHostPreferences()
	p.PreferredIP = strings.TrimSpace(p.PreferredIP)
	p.RelayURL = strings.TrimRight(strings.TrimSpace(p.RelayURL), "/")
	if p.RelayURL == "" {
		p.RelayURL = d.RelayURL
	}
	if !strings.HasPrefix(p.RelayURL, "https://") && !strings.HasPrefix(p.RelayURL, "http://127.0.0.1") && !strings.HasPrefix(p.RelayURL, "http://localhost") {
		p.RelayEnabled = false
	}
	if p.CaptureMaxWidth < 960 || p.CaptureMaxWidth > 3840 {
		p.CaptureMaxWidth = d.CaptureMaxWidth
	}
	if p.CaptureFPS < 3 || p.CaptureFPS > 30 {
		p.CaptureFPS = d.CaptureFPS
	}
	if p.JPEGQuality < 45 || p.JPEGQuality > 95 {
		p.JPEGQuality = d.JPEGQuality
	}
	switch p.Theme {
	case "midnight", "graphite", "light":
	default:
		p.Theme = d.Theme
	}
	switch p.Accent {
	case "violet", "blue", "teal", "rose", "amber":
	default:
		p.Accent = d.Accent
	}
	return p
}

func preferencesPath() string { return filepath.Join(appDataDirectory(), "preferences.json") }

func loadHostPreferences() HostPreferences {
	p := defaultHostPreferences()
	b, err := os.ReadFile(preferencesPath())
	if err == nil {
		_ = json.Unmarshal(b, &p)
	}
	return normalizeHostPreferences(p)
}

func saveHostPreferences(p HostPreferences) error {
	p = normalizeHostPreferences(p)
	if err := os.MkdirAll(appDataDirectory(), 0755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	tmp := preferencesPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, preferencesPath())
}
