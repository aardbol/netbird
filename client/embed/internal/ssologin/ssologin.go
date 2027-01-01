// Package ssologin drives an interactive OAuth login (PKCE or device flow)
// for an embedded NetBird client.
package ssologin

import (
	"context"
	"errors"
	"sync"

	"github.com/netbirdio/netbird/client/internal/auth"
)

var ErrClosed = errors.New("sso login already closed")

// AuthClient is the subset of *auth.Auth needed to begin and complete a login.
type AuthClient interface {
	IsLoginRequired(context.Context) (bool, error)
	GetOAuthFlow(context.Context, bool, bool, string) (auth.OAuthFlow, error)
	Login(context.Context, string, string) (error, bool)
	Close() error
}

// FlowInfo is the user-facing information needed to complete an OAuth flow.
type FlowInfo struct {
	UserCode                string
	VerificationURI         string
	VerificationURIComplete string
	ExpiresIn               int
	Interval                int
}

// Login is an in-progress interactive OAuth login.
type Login struct {
	mu     sync.Mutex
	auth   AuthClient
	flow   auth.OAuthFlow
	info   auth.AuthFlowInfo
	closed bool
}

// Start requests an OAuth flow and its user-facing authorization info.
// The auth client is closed if requesting the flow info fails.
func Start(ctx context.Context, authClient AuthClient, forceDeviceAuth bool, hint string) (*Login, error) {
	flow, err := authClient.GetOAuthFlow(ctx, forceDeviceAuth, false, hint)
	if err != nil {
		_ = authClient.Close()
		return nil, err
	}
	info, err := flow.RequestAuthInfo(ctx)
	if err != nil {
		_ = authClient.Close()
		return nil, err
	}
	return &Login{auth: authClient, flow: flow, info: info}, nil
}

// Info returns the authorization URL/code to show to the user.
func (l *Login) Info() FlowInfo {
	return FlowInfo{
		UserCode:                l.info.UserCode,
		VerificationURI:         l.info.VerificationURI,
		VerificationURIComplete: l.info.VerificationURIComplete,
		ExpiresIn:               l.info.ExpiresIn,
		Interval:                l.info.Interval,
	}
}

// Wait blocks until the user completes authorization, then logs the peer in
// with the resulting JWT and returns the account email if the IdP supplied one.
func (l *Login) Wait(ctx context.Context) (string, error) {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return "", ErrClosed
	}
	flow := l.flow
	info := l.info
	l.mu.Unlock()

	token, err := flow.WaitToken(ctx, info)
	if err != nil {
		return "", err
	}

	loginErr, _ := l.auth.Login(ctx, "", token.GetTokenToUse())
	if loginErr != nil {
		return "", loginErr
	}
	return token.Email, nil
}

// Close releases the auth client. It is safe to call more than once.
func (l *Login) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return nil
	}
	l.closed = true
	return l.auth.Close()
}
