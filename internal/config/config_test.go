package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadFromFileCreatesDefaultWhenMissing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hopsock.json")

	cfg, err := LoadFromFile(path)
	if err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}
	if cfg.ListenAddr != "127.0.0.1" || cfg.ListenPort != 10808 || cfg.Protocol != ProtoMixed {
		t.Fatalf("unexpected default config: %+v", cfg)
	}
	if len(cfg.Hops) != 1 || cfg.Hops[0].Port != 22 || cfg.Hops[0].Username != "root" {
		t.Fatalf("unexpected default hops: %+v", cfg.Hops)
	}

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected hopsock.json to be created automatically: %v", err)
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hopsock.json")

	in := AppConfig{
		ListenAddr: "0.0.0.0",
		ListenPort: 10809,
		Protocol:   ProtoSOCKS5,
		Hops: []HopConfig{
			{
				ID:       "hop-a",
				Host:     "10.0.0.1",
				Port:     2222,
				Username: "ops",
				AuthType: AuthPassword,
				Password: "secret",
			},
			{
				ID:         "hop-b",
				Host:       "10.0.0.2",
				Port:       22,
				Username:   "admin",
				AuthType:   AuthKey,
				KeyPath:    "~/.ssh/id_ed25519",
				Passphrase: "pass",
			},
		},
	}

	if err := SaveToFile(path, in); err != nil {
		t.Fatalf("SaveToFile failed: %v", err)
	}

	out, err := LoadFromFile(path)
	if err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}
	if out.ListenAddr != in.ListenAddr || out.ListenPort != in.ListenPort || out.Protocol != in.Protocol {
		t.Fatalf("mismatch config: got %+v, want %+v", out, in)
	}
	if len(out.Hops) != 2 || out.Hops[1].KeyPath != in.Hops[1].KeyPath || out.Hops[1].Passphrase != in.Hops[1].Passphrase {
		t.Fatalf("mismatch hops: got %+v, want %+v", out.Hops, in.Hops)
	}
}

func TestNormalizeAndValidate(t *testing.T) {
	cfg := AppConfig{
		ListenAddr: "8.8.8.8",
		ListenPort: 99999,
		Protocol:   "unknown",
		Hops:       nil,
	}
	cfg.Normalize()

	if cfg.ListenAddr != "127.0.0.1" || cfg.ListenPort != 10808 || cfg.Protocol != ProtoMixed {
		t.Fatalf("Normalize failed: %+v", cfg)
	}
	if len(cfg.Hops) != 1 {
		t.Fatalf("expected 1 default hop after Normalize, got %d", len(cfg.Hops))
	}

	if err := cfg.ValidateForConnect(); err == nil || !strings.Contains(err.Error(), "#1") {
		t.Fatalf("expected #1 host validation error, got: %v", err)
	}

	cfg.Hops[0].Host = "example.com"
	cfg.Hops[0].AuthType = AuthKey
	cfg.Hops[0].KeyPath = ""
	if err := cfg.ValidateForConnect(); err == nil || !strings.Contains(err.Error(), "私钥") {
		t.Fatalf("expected key path validation error, got: %v", err)
	}
}
