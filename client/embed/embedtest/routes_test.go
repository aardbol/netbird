package embedtest

import (
	"path/filepath"
	"testing"

	"github.com/netbirdio/netbird/client/embed"
)

func TestRoutesBeforeStartReturnsError(t *testing.T) {
	c, err := embed.New(embed.Options{
		DeviceName: "routes-peer",
		ConfigPath: filepath.Join(t.TempDir(), "netbird.json"),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := c.Routes(); err == nil {
		t.Fatal("Routes before Start unexpectedly succeeded")
	}
}
