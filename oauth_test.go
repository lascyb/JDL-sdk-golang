package jdl

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestSignRefresh(t *testing.T) {
	got := signRefresh("demo", "demo", "demo", "2020-01-01 00:00:00")
	content := "demo" + "app_key" + "demo" + "refresh_token" + "demo" + "timestamp" + "2020-01-01 00:00:00" + "demo"
	sum := md5.Sum([]byte(content))
	want := strings.ToUpper(hex.EncodeToString(sum[:]))
	if got != want {
		t.Fatalf("sign = %s, want %s", got, want)
	}
	if got != strings.ToUpper(got) {
		t.Fatalf("sign must be uppercase: %s", got)
	}
}

func TestRefreshTokenMissingConfig(t *testing.T) {
	c, err := NewClient("k", "s")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.RefreshToken(context.Background()); !errors.Is(err, ErrMissingRefreshToken) {
		t.Fatalf("err = %v, want ErrMissingRefreshToken", err)
	}

	c, err = NewClient("k", "s", WithRefreshToken("rt"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.RefreshToken(context.Background()); !errors.Is(err, ErrMissingOAuthBaseURL) {
		t.Fatalf("err = %v, want ErrMissingOAuthBaseURL", err)
	}
}

func TestRefreshTokenSuccess(t *testing.T) {
	var got captured
	var hooked Token
	srv := newTestServer(t, http.StatusOK, `{
		"code": 1000,
		"message": "success",
		"data": {
			"accessExpire": "2025-11-26 19:39:15",
			"accessToken": "new-access",
			"clientId": "app-key",
			"refreshExpire": "2025-12-26 19:39:15",
			"refreshToken": "new-refresh",
			"sellerId": "seller-1"
		}
	}`, &got)

	c, err := NewClient("key", "secret",
		WithAccessToken("old-access"),
		WithRefreshToken("old-refresh"),
		WithOAuthBaseURL(srv.URL),
		WithTokenHook(func(tok Token) { hooked = tok }),
	)
	if err != nil {
		t.Fatal(err)
	}
	c.now = fixedNow

	tok, err := c.RefreshToken(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tok.AccessToken != "new-access" || tok.RefreshToken != "new-refresh" || tok.SellerID != "seller-1" {
		t.Fatalf("token = %+v", tok)
	}
	if c.AccessToken() != "new-access" || c.RefreshTokenValue() != "new-refresh" {
		t.Fatalf("client tokens = %s / %s", c.AccessToken(), c.RefreshTokenValue())
	}
	if hooked.AccessToken != "new-access" {
		t.Fatalf("hook not called: %+v", hooked)
	}

	if got.method != http.MethodGet || got.path != "/oauth/refresh" {
		t.Fatalf("method/path = %s %s", got.method, got.path)
	}
	wantQuery := map[string]string{
		"app_key":       "key",
		"refresh_token": "old-refresh",
		"timestamp":     "2020-01-01 08:00:00",
		"sign":          signRefresh("secret", "key", "old-refresh", "2020-01-01 08:00:00"),
	}
	for k, v := range wantQuery {
		if got.query[k] != v {
			t.Fatalf("query %s = %q, want %q", k, got.query[k], v)
		}
	}
}

func TestRefreshTokenBusinessError(t *testing.T) {
	var got captured
	srv := newTestServer(t, http.StatusOK, `{"code":2005,"message":"invalid refresh_token","data":{}}`, &got)
	c, err := NewClient("k", "s", WithRefreshToken("bad"), WithOAuthBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	c.now = fixedNow

	_, err = c.RefreshToken(context.Background())
	var oauthErr *OAuthError
	if !errors.As(err, &oauthErr) {
		t.Fatalf("err = %v, want *OAuthError", err)
	}
	if oauthErr.Code != 2005 || oauthErr.Message != "invalid refresh_token" {
		t.Fatalf("oauthErr = %+v", oauthErr)
	}
	if c.AccessToken() != "" {
		t.Fatalf("access token should stay empty, got %q", c.AccessToken())
	}
}

func TestRefreshTokenHTTPError(t *testing.T) {
	var got captured
	srv := newTestServer(t, http.StatusBadGateway, `gateway`, &got)
	c, err := NewClient("k", "s", WithRefreshToken("rt"), WithOAuthBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.RefreshToken(context.Background())
	var oauthErr *OAuthError
	if !errors.As(err, &oauthErr) {
		t.Fatalf("err = %v, want *OAuthError", err)
	}
	if oauthErr.StatusCode != http.StatusBadGateway || string(oauthErr.Body) != "gateway" {
		t.Fatalf("oauthErr = %+v", oauthErr)
	}
}

func TestSetTokenHelpers(t *testing.T) {
	c, err := NewClient("k", "s", WithAccessToken("a1"), WithRefreshToken("r1"))
	if err != nil {
		t.Fatal(err)
	}
	if c.AccessToken() != "a1" || c.RefreshTokenValue() != "r1" {
		t.Fatalf("initial = %s / %s", c.AccessToken(), c.RefreshTokenValue())
	}
	c.SetAccessToken("a2")
	c.SetRefreshToken("r2")
	if c.AccessToken() != "a2" || c.RefreshTokenValue() != "r2" {
		t.Fatalf("after set = %s / %s", c.AccessToken(), c.RefreshTokenValue())
	}
}

func TestDoUsesUpdatedAccessToken(t *testing.T) {
	var got captured
	srv := newTestServer(t, http.StatusOK, `{}`, &got)
	c, err := NewClient("key", "secret", WithBaseURL(srv.URL), WithDomain("D"), WithAccessToken("old"))
	if err != nil {
		t.Fatal(err)
	}
	c.now = fixedNow
	c.SetAccessToken("fresh")

	if _, err := c.DoRaw(context.Background(), "/p", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if got.query["access_token"] != "fresh" {
		t.Fatalf("access_token = %q", got.query["access_token"])
	}
}
