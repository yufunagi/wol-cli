package config

import (
	"path/filepath"
	"testing"

	"wol/internal/wol"
)

func TestParseAndFormatRoundTrip(t *testing.T) {
	cfg := New()
	cfg.Targets["main-pc"] = Target{
		MAC:         "AA:BB:CC:DD:EE:FF",
		Port:        9,
		Broadcast:   "192.168.1.255",
		Interface:   "Ethernet",
		Description: "Desktop PC",
	}
	cfg.Targets["my nas"] = Target{
		MAC:         "11:22:33:44:55:66",
		Port:        7,
		Broadcast:   wol.DefaultBroadcast,
		Description: `Home "NAS" #1`,
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "config.toml")

	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if len(loaded.Targets) != 2 {
		t.Fatalf("len(Targets) = %d, want 2", len(loaded.Targets))
	}

	for name, want := range cfg.Targets {
		got, ok := loaded.Targets[name]
		if !ok {
			t.Fatalf("missing target %q", name)
		}
		if got != want {
			t.Errorf("target %q = %+v, want %+v", name, got, want)
		}
	}
}

func TestParseCommentsAndDefaults(t *testing.T) {
	raw := `
# Global comment
[targets.server]
mac = 'aa-bb-cc-dd-ee-ff' # inline comment
# port omitted -> default 9
# broadcast omitted -> default 255.255.255.255
description = "Contains # hash"
`
	cfg, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	got, ok := cfg.Targets["server"]
	if !ok {
		t.Fatalf("missing target server")
	}
	if got.MAC != "aa-bb-cc-dd-ee-ff" {
		t.Errorf("MAC = %q", got.MAC)
	}
	if got.Port != wol.DefaultPort {
		t.Errorf("Port = %d, want %d", got.Port, wol.DefaultPort)
	}
	if got.Broadcast != wol.DefaultBroadcast {
		t.Errorf("Broadcast = %q, want %q", got.Broadcast, wol.DefaultBroadcast)
	}
	if got.Description != "Contains # hash" {
		t.Errorf("Description = %q, want %q", got.Description, "Contains # hash")
	}
}

func TestLoadNonExistentReturnsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "does-not-exist.toml")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load non-existent: %v", err)
	}
	if len(cfg.Targets) != 0 {
		t.Fatalf("expected empty targets, got %d", len(cfg.Targets))
	}
}
