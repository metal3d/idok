package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseConfig(t *testing.T) {
	config := &Config{
		Targetport:   8080,
		Localport:    8080,
		Sshuser:      "pi",
		Sshport:      22,
		ReleaseCheck: true,
	}

	content := `
# comment

target = 192.168.1.10
targetport = 8081
login = kodi
password = secret
localport =
sshuser =
sshpass = raspberry
sshport = 2222
ssh = true
release-check = false
`
	if err := parseConfig(content, config); err != nil {
		t.Fatalf("parseConfig returned an error: %v", err)
	}

	if config.Target != "192.168.1.10" {
		t.Errorf("Target = %q, want %q", config.Target, "192.168.1.10")
	}
	if config.Targetport != 8081 {
		t.Errorf("Targetport = %d, want %d", config.Targetport, 8081)
	}
	if config.User != "kodi" {
		t.Errorf("User = %q, want %q", config.User, "kodi")
	}
	if config.Password != "secret" {
		t.Errorf("Password = %q, want %q", config.Password, "secret")
	}
	if config.Localport != 8080 {
		t.Errorf("Localport = %d, want default %d", config.Localport, 8080)
	}
	if config.Sshuser != "pi" {
		t.Errorf("Sshuser = %q, want default %q", config.Sshuser, "pi")
	}
	if config.Sshpassword != "raspberry" {
		t.Errorf("Sshpassword = %q, want %q", config.Sshpassword, "raspberry")
	}
	if config.Sshport != 2222 {
		t.Errorf("Sshport = %d, want %d", config.Sshport, 2222)
	}
	if !config.Ssh {
		t.Error("Ssh = false, want true")
	}
	if config.ReleaseCheck {
		t.Error("ReleaseCheck = true, want false")
	}
}

func TestParseConfigErrors(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{"missing equals", "target"},
		{"unknown key", "unknown = value"},
		{"targetport not int", "targetport = port"},
		{"localport not int", "localport = port"},
		{"sshport not int", "sshport = port"},
		{"ssh not bool", "ssh = maybe"},
		{"release-check not bool", "release-check = maybe"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := parseConfig(tt.content, &Config{}); err == nil {
				t.Fatalf("parseConfig(%q) returned no error", tt.content)
			}
		})
	}
}

func TestLoadLocalConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "idok.conf")
	if err := os.WriteFile(path, []byte("target = kodi.local\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	config := &Config{}
	if err := LoadLocalConfig(path, config); err != nil {
		t.Fatalf("LoadLocalConfig returned an error: %v", err)
	}
	if config.Target != "kodi.local" {
		t.Errorf("Target = %q, want %q", config.Target, "kodi.local")
	}

	if err := LoadLocalConfig(filepath.Join(t.TempDir(), "missing.conf"), config); err == nil {
		t.Error("LoadLocalConfig on a missing file returned no error")
	}
}
