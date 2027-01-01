package embedtest

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/netbirdio/netbird/client/embed"
)

func TestLiveSSOLoginInfo(t *testing.T) {
	if os.Getenv("NB_LIVE_SSO") != "1" {
		t.Skip("set NB_LIVE_SSO=1 to probe NetBird Cloud SSO")
	}
	c, err := embed.New(embed.Options{
		DeviceName: "android-dev-sso-probe",
		ConfigPath: filepath.Join(t.TempDir(), "netbird.json"),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	login, err := c.StartSSOLogin(ctx)
	if err != nil {
		t.Fatalf("StartSSOLogin: %v", err)
	}
	defer login.Close()
	info := login.Info()
	if info.UserCode == "" && info.VerificationURI == "" && info.VerificationURIComplete == "" {
		t.Fatalf("empty SSO flow info: %+v", info)
	}
	t.Logf("sso flow: userCode=%q verificationURI=%q complete=%q expiresIn=%d interval=%d",
		info.UserCode, info.VerificationURI, info.VerificationURIComplete, info.ExpiresIn, info.Interval)
}
