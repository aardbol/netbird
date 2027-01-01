package embedtest

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/netbirdio/netbird/client/embed"
)

func TestLiveSavedSessionStartAndDNSInfo(t *testing.T) {
	key := os.Getenv("NB_SETUP_KEY")
	if key == "" {
		t.Skip("NB_SETUP_KEY not set")
	}
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "netbird.json")
	statePath := filepath.Join(dir, "state.json")

	register, err := embed.New(embed.Options{
		DeviceName: "android-dev-saved-session-test",
		SetupKey:   key,
		ConfigPath: cfgPath,
		StatePath:  statePath,
		LogLevel:   "warn",
	})
	if err != nil {
		t.Fatalf("New register client: %v", err)
	}
	regCtx, regCancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer regCancel()
	if err := register.Start(regCtx); err != nil {
		t.Fatalf("register Start: %v", err)
	}
	stopCtx, stopCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer stopCancel()
	if err := register.Stop(stopCtx); err != nil {
		t.Fatalf("register Stop: %v", err)
	}

	// Second client has no setup key/JWT; only the persisted config/state.
	session, err := embed.New(embed.Options{
		DeviceName: "android-dev-saved-session-test",
		ConfigPath: cfgPath,
		StatePath:  statePath,
		LogLevel:   "warn",
	})
	if err != nil {
		t.Fatalf("New session client: %v", err)
	}
	startCtx, startCancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer startCancel()
	if err := session.Start(startCtx); err != nil {
		t.Fatalf("saved-session Start: %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = session.Stop(ctx)
	}()

	dns, err := session.DNSInfo()
	if err != nil {
		t.Fatalf("DNSInfo: %v", err)
	}
	if dns.IP == "" || dns.Port != 53 {
		t.Fatalf("unexpected DNSInfo: %+v", dns)
	}
	t.Logf("dns info: ip=%s port=%d searchDomains=%v", dns.IP, dns.Port, dns.SearchDomains)
}
