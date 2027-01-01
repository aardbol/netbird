package embedtest

import (
	"path/filepath"
	"testing"

	"github.com/netbirdio/netbird/client/embed"
)

func TestDNSInfoBeforeStartReturnsError(t *testing.T) {
	c, err := embed.New(embed.Options{
		DeviceName: "dns-info-peer",
		ConfigPath: filepath.Join(t.TempDir(), "netbird.json"),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if _, err := c.DNSInfo(); err == nil {
		t.Fatal("DNSInfo before Start unexpectedly succeeded")
	}
}
