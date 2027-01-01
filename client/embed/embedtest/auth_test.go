package embedtest

import (
	"path/filepath"
	"testing"

	"github.com/netbirdio/netbird/client/embed"
)

func TestNewAllowsSavedSessionWithoutCredentials(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "netbird.json")

	c, err := embed.New(embed.Options{
		DeviceName: "saved-session-peer",
		ConfigPath: configPath,
	})
	if err != nil {
		t.Fatalf("New with persisted ConfigPath and no credentials: %v", err)
	}
	if c == nil {
		t.Fatal("New returned nil client")
	}
}

func TestNewRequiresCredentialsWithoutConfigPath(t *testing.T) {
	if _, err := embed.New(embed.Options{}); err == nil {
		t.Fatal("New without ConfigPath or credentials unexpectedly succeeded")
	}
}
