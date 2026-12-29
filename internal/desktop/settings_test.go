package desktop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSettingsSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.json")
	want := Settings{
		TCPAddress:       "127.0.0.1:18080",
		UDPAddress:       "127.0.0.1:19999",
		BroadcastAddress: "127.0.0.1:19998",
		SearchTimeout:    7,
	}
	if err := saveSettings(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := loadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("loaded settings = %+v, want %+v", got, want)
	}
}

func TestLoadSettingsDefaultsWhenMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	got, err := loadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != DefaultSettings() {
		t.Fatalf("defaults = %+v, want %+v", got, DefaultSettings())
	}
}

func TestSettingsValidation(t *testing.T) {
	if err := DefaultSettings().validate(); err != nil {
		t.Fatalf("default settings invalid: %v", err)
	}
	tests := []struct {
		name   string
		change func(*Settings)
	}{
		{name: "tcp hostname", change: func(s *Settings) { s.TCPAddress = "localhost:8080" }},
		{name: "tcp zero port", change: func(s *Settings) { s.TCPAddress = ":0" }},
		{name: "tcp too large port", change: func(s *Settings) { s.TCPAddress = ":65536" }},
		{name: "udp hostname", change: func(s *Settings) { s.UDPAddress = "localhost:9999" }},
		{name: "udp ipv6", change: func(s *Settings) { s.UDPAddress = "[::1]:9999" }},
		{name: "broadcast empty host", change: func(s *Settings) { s.BroadcastAddress = ":9999" }},
		{name: "broadcast hostname", change: func(s *Settings) { s.BroadcastAddress = "localhost:9999" }},
		{name: "timeout too small", change: func(s *Settings) { s.SearchTimeout = 0 }},
		{name: "timeout too large", change: func(s *Settings) { s.SearchTimeout = 61 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings := DefaultSettings()
			tt.change(&settings)
			if err := settings.validate(); err == nil {
				t.Fatalf("validate(%+v) = nil, want error", settings)
			}
		})
	}
}

func TestConfigPathUsesEnvironment(t *testing.T) {
	want := filepath.Join(t.TempDir(), "custom-settings.json")
	t.Setenv("LOCAL_SENDER_CONFIG", want)
	got, err := ConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("ConfigPath() = %q, want %q", got, want)
	}
}

func TestConfigPathDefault(t *testing.T) {
	t.Setenv("LOCAL_SENDER_CONFIG", "")
	got, err := ConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	normalized := filepath.ToSlash(got)
	if !strings.HasSuffix(normalized, "/local-sender/settings.json") {
		t.Fatalf("default ConfigPath() = %q, want .../local-sender/settings.json", got)
	}
}

func TestDatabasePathIsPerConfig(t *testing.T) {
	dir := t.TempDir()
	if got, want := databasePath(filepath.Join(dir, "settings.json")), filepath.Join(dir, "local-sender.db"); got != want {
		t.Fatalf("databasePath(default) = %q, want %q", got, want)
	}
	first := databasePath(filepath.Join(dir, "first.json"))
	second := databasePath(filepath.Join(dir, "second.json"))
	if first == second {
		t.Fatalf("different configs share database %q", first)
	}
	if got, want := first, filepath.Join(dir, "first.db"); got != want {
		t.Fatalf("databasePath(first) = %q, want %q", got, want)
	}
}

func TestLegacyThemeSettingsPreserveNetworkConfiguration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	data := []byte(`{"tcpAddress":":8088","udpAddress":":9998","broadcastAddress":"192.168.1.255:9998","searchTimeout":7,"theme":"light"}`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	settings, err := loadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	if settings.TCPAddress != ":8088" || settings.UDPAddress != ":9998" || settings.BroadcastAddress != "192.168.1.255:9998" || settings.SearchTimeout != 7 {
		t.Fatalf("legacy network settings lost: %+v", settings)
	}
}
