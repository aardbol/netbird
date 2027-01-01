package embedtest

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/netbirdio/netbird/client/embed"
)

func TestClientAuthMethodsReportManagementErrors(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "netbird.json")
	c, err := embed.New(embed.Options{
		DeviceName:    "auth-error-peer",
		ConfigPath:    cfg,
		ManagementURL: "http://127.0.0.1:1",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := c.IsLoginRequired(ctx); err == nil {
		t.Fatal("IsLoginRequired against unreachable management unexpectedly succeeded")
	}

	ctx2, cancel2 := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel2()
	if _, err := c.StartSSOLogin(ctx2); err == nil {
		t.Fatal("StartSSOLogin against unreachable management unexpectedly succeeded")
	}

	var login *embed.SSOLogin
	_ = login
}
