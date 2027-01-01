package embed

import (
	"context"
	"errors"

	"github.com/netbirdio/netbird/client/embed/internal/ssologin"
	"github.com/netbirdio/netbird/client/internal/auth"
)

// SSOLoginInfo is the user-facing information required to complete an
// interactive OAuth login.
type SSOLoginInfo struct {
	UserCode                string
	VerificationURI         string
	VerificationURIComplete string
	ExpiresIn               int
	Interval                int
}

// SSOLogin represents an in-progress interactive OAuth login.
type SSOLogin struct {
	inner *ssologin.Login
}

func (c *Client) newAuthClient(ctx context.Context) (*auth.Auth, error) {
	return auth.NewAuth(ctx, c.config.PrivateKey, c.config.ManagementURL, c.config)
}

// IsSSOSupported reports whether the management server advertises an SSO
// authorization flow.
func (c *Client) IsSSOSupported(ctx context.Context) (bool, error) {
	authClient, err := c.newAuthClient(ctx)
	if err != nil {
		return false, err
	}
	defer authClient.Close()
	return authClient.IsSSOSupported(ctx)
}

// IsLoginRequired reports whether management requires an interactive login
// (or registration) before the client can connect.
func (c *Client) IsLoginRequired(ctx context.Context) (bool, error) {
	authClient, err := c.newAuthClient(ctx)
	if err != nil {
		return false, err
	}
	defer authClient.Close()
	return authClient.IsLoginRequired(ctx)
}

// StartSSOLogin begins an interactive OAuth login. The returned login exposes
// the URL/user code to show the user; call Wait to complete the login. Callers
// must Close the login when done.
func (c *Client) StartSSOLogin(ctx context.Context) (*SSOLogin, error) {
	authClient, err := c.newAuthClient(ctx)
	if err != nil {
		return nil, err
	}
	login, err := ssologin.Start(ctx, authClient, false, "")
	if err != nil {
		return nil, err
	}
	return &SSOLogin{inner: login}, nil
}

// Info returns the authorization URL and user code to present to the user.
func (l *SSOLogin) Info() SSOLoginInfo {
	if l == nil || l.inner == nil {
		return SSOLoginInfo{}
	}
	info := l.inner.Info()
	return SSOLoginInfo{
		UserCode:                info.UserCode,
		VerificationURI:         info.VerificationURI,
		VerificationURIComplete: info.VerificationURIComplete,
		ExpiresIn:               info.ExpiresIn,
		Interval:                info.Interval,
	}
}

// Wait blocks until the user completes authorization and logs the peer in.
// It returns the account email when supplied by the identity provider.
func (l *SSOLogin) Wait(ctx context.Context) (string, error) {
	if l == nil || l.inner == nil {
		return "", errors.New("sso login not initialized")
	}
	return l.inner.Wait(ctx)
}

// Close releases the login's management connection. Safe to call repeatedly.
func (l *SSOLogin) Close() error {
	if l == nil || l.inner == nil {
		return nil
	}
	return l.inner.Close()
}
