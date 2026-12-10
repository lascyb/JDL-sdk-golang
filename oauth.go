package jdl

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const oauthRefreshPath = "/oauth/refresh"

// Token OAuth 刷新成功后返回的令牌信息。
type Token struct {
	AccessExpire  string `json:"accessExpire"`
	AccessToken   string `json:"accessToken"`
	ClientID      string `json:"clientId"`
	RefreshExpire string `json:"refreshExpire"`
	RefreshToken  string `json:"refreshToken"`
	SellerID      string `json:"sellerId"`
}

type oauthRefreshResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    Token  `json:"data"`
}

// AccessToken 返回当前默认 access_token。
func (c *Client) AccessToken() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.accessToken
}

// RefreshTokenValue 返回当前 refresh_token。
func (c *Client) RefreshTokenValue() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.refreshToken
}

// SetAccessToken 更新默认 access_token。
func (c *Client) SetAccessToken(token string) {
	c.mu.Lock()
	c.accessToken = token
	c.mu.Unlock()
}

// SetRefreshToken 更新 refresh_token。
func (c *Client) SetRefreshToken(token string) {
	c.mu.Lock()
	c.refreshToken = token
	c.mu.Unlock()
}

// RefreshToken 调用国际站 OAuth /oauth/refresh 刷新令牌。
//
// 成功时更新 Client 内的 access_token / refresh_token，并触发 WithTokenHook。
// 平台约定：access_token 临过期超过 10 天时会原样返回旧令牌；10 天内才会延期并换新 refresh_token。
func (c *Client) RefreshToken(ctx context.Context) (*Token, error) {
	c.mu.RLock()
	refreshToken := c.refreshToken
	oauthBaseURL := c.oauthBaseURL
	appKey := c.appKey
	appSecret := c.appSecret
	httpClient := c.httpClient
	userAgent := c.userAgent
	now := c.now
	hook := c.tokenHook
	c.mu.RUnlock()

	if refreshToken == "" {
		return nil, ErrMissingRefreshToken
	}
	if oauthBaseURL == "" {
		return nil, ErrMissingOAuthBaseURL
	}

	timestamp := now().In(gmt8).Format("2006-01-02 15:04:05")
	sign := signRefresh(appSecret, appKey, refreshToken, timestamp)

	query := url.Values{}
	query.Set("app_key", appKey)
	query.Set("refresh_token", refreshToken)
	query.Set("timestamp", timestamp)
	query.Set("sign", sign)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, oauthBaseURL+oauthRefreshPath+"?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("jdl: build oauth request: %w", err)
	}
	httpReq.Header.Set("User-Agent", userAgent)

	httpResp, err := httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("jdl: send oauth request: %w", err)
	}
	defer httpResp.Body.Close()

	raw, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("jdl: read oauth response: %w", err)
	}
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, &OAuthError{StatusCode: httpResp.StatusCode, Body: raw}
	}

	var resp oauthRefreshResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("jdl: decode oauth response: %w", err)
	}
	if resp.Code != 1000 {
		return nil, &OAuthError{Code: resp.Code, Message: resp.Message, StatusCode: httpResp.StatusCode, Body: raw}
	}
	if resp.Data.AccessToken == "" {
		return nil, fmt.Errorf("jdl: oauth response missing accessToken")
	}

	token := resp.Data
	c.mu.Lock()
	c.accessToken = token.AccessToken
	if token.RefreshToken != "" {
		c.refreshToken = token.RefreshToken
	}
	c.mu.Unlock()

	if hook != nil {
		hook(token)
	}
	return &token, nil
}

// signRefresh 按国际站 OAuth 文档计算刷新签名：MD5 大写十六进制。
func signRefresh(appSecret, appKey, refreshToken, timestamp string) string {
	var b strings.Builder
	b.Grow(2*len(appSecret) + len(appKey) + len(refreshToken) + len(timestamp) + 32)
	b.WriteString(appSecret)
	b.WriteString("app_key")
	b.WriteString(appKey)
	b.WriteString("refresh_token")
	b.WriteString(refreshToken)
	b.WriteString("timestamp")
	b.WriteString(timestamp)
	b.WriteString(appSecret)
	sum := md5.Sum([]byte(b.String()))
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}
