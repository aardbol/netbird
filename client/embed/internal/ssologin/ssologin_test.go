package ssologin

import (
	"context"
	"errors"
	"testing"

	"github.com/netbirdio/netbird/client/internal/auth"
)

type fakeAuthClient struct {
	flow      auth.OAuthFlow
	flowErr   error
	closed    bool
	loginJWT  string
	loginErr  error
	loginCall int
}

func (f *fakeAuthClient) IsLoginRequired(context.Context) (bool, error) { return true, nil }

func (f *fakeAuthClient) GetOAuthFlow(context.Context, bool, bool, string) (auth.OAuthFlow, error) {
	if f.flowErr != nil {
		return nil, f.flowErr
	}
	return f.flow, nil
}

func (f *fakeAuthClient) Login(_ context.Context, _ string, jwtToken string) (error, bool) {
	f.loginCall++
	f.loginJWT = jwtToken
	return f.loginErr, false
}

func (f *fakeAuthClient) Close() error {
	f.closed = true
	return nil
}

type fakeFlow struct {
	info       auth.AuthFlowInfo
	infoErr    error
	token      auth.TokenInfo
	tokenErr   error
	waitCalled bool
}

func (f *fakeFlow) RequestAuthInfo(context.Context) (auth.AuthFlowInfo, error) {
	if f.infoErr != nil {
		return auth.AuthFlowInfo{}, f.infoErr
	}
	return f.info, nil
}

func (f *fakeFlow) WaitToken(_ context.Context, got auth.AuthFlowInfo) (auth.TokenInfo, error) {
	f.waitCalled = true
	if f.tokenErr != nil {
		return auth.TokenInfo{}, f.tokenErr
	}
	return f.token, nil
}

func (f *fakeFlow) GetClientID(context.Context) string { return "client-id" }

func TestStartCopiesFlowInfoAndClosesAuthOnFailure(t *testing.T) {
	flow := &fakeFlow{
		info: auth.AuthFlowInfo{
			UserCode:                "ABCD-EFGH",
			VerificationURI:         "https://login.example/device",
			VerificationURIComplete: "https://login.example/device?code=ABCD-EFGH",
			ExpiresIn:               600,
			Interval:                5,
		},
	}
	authClient := &fakeAuthClient{flow: flow}

	login, err := Start(context.Background(), authClient, false, "")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	info := login.Info()
	if info.UserCode != "ABCD-EFGH" || info.VerificationURI != "https://login.example/device" ||
		info.VerificationURIComplete != "https://login.example/device?code=ABCD-EFGH" ||
		info.ExpiresIn != 600 || info.Interval != 5 {
		t.Fatalf("unexpected flow info: %+v", info)
	}

	flowErr := errors.New("request info failed")
	flow2 := &fakeFlow{infoErr: flowErr}
	authClient2 := &fakeAuthClient{flow: flow2}
	if _, err := Start(context.Background(), authClient2, false, ""); !errors.Is(err, flowErr) {
		t.Fatalf("Start error = %v, want %v", err, flowErr)
	}
	if !authClient2.closed {
		t.Fatal("auth client was not closed after RequestAuthInfo failure")
	}
}

func TestWaitLogsInWithTokenAndReturnsEmail(t *testing.T) {
	flow := &fakeFlow{
		info:  auth.AuthFlowInfo{UserCode: "ABCD-EFGH"},
		token: auth.TokenInfo{AccessToken: "access-token", Email: "user@example.com"},
	}
	authClient := &fakeAuthClient{flow: flow}
	login, err := Start(context.Background(), authClient, false, "")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	email, err := login.Wait(context.Background())
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if email != "user@example.com" {
		t.Fatalf("email = %q, want user@example.com", email)
	}
	if !flow.waitCalled {
		t.Fatal("WaitToken was not called")
	}
	if authClient.loginCall != 1 || authClient.loginJWT != "access-token" {
		t.Fatalf("Login called %d times with jwt %q, want 1 with access-token", authClient.loginCall, authClient.loginJWT)
	}
}

func TestWaitReturnsTokenAndLoginErrors(t *testing.T) {
	tokenErr := errors.New("wait failed")
	login, err := Start(context.Background(), &fakeAuthClient{flow: &fakeFlow{tokenErr: tokenErr}}, false, "")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if _, err := login.Wait(context.Background()); !errors.Is(err, tokenErr) {
		t.Fatalf("Wait error = %v, want %v", err, tokenErr)
	}

	loginErr := errors.New("login failed")
	login2, err := Start(context.Background(), &fakeAuthClient{
		flow:     &fakeFlow{token: auth.TokenInfo{AccessToken: "jwt"}},
		loginErr: loginErr,
	}, false, "")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if _, err := login2.Wait(context.Background()); !errors.Is(err, loginErr) {
		t.Fatalf("Wait error = %v, want %v", err, loginErr)
	}
}

func TestCloseIsIdempotent(t *testing.T) {
	authClient := &fakeAuthClient{flow: &fakeFlow{}}
	login, err := Start(context.Background(), authClient, false, "")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := login.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := login.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if !authClient.closed {
		t.Fatal("auth client was not closed")
	}
}
