// Package jdl 是京东物流开放平台（LOP）的 Go 基础 SDK。
//
// 协议参考：https://iopen.jdl.com/us/#/devSupport/163116
package jdl

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// BaseURLProd 国内生产环境。
	BaseURLProd = "https://api.jdl.com"
	// BaseURLUAT 国内预发环境。
	BaseURLUAT = "https://uat-api.jdl.com"
	// BaseURLIntl 国际生产环境。
	BaseURLIntl = "https://intl-api.jdl.com"

	// OAuthBaseURLUS 美国站 OAuth 生产环境。
	OAuthBaseURLUS = "https://us-oauth.jdl.com"
	// OAuthBaseURLUSUAT 美国站 OAuth 预发环境。
	OAuthBaseURLUSUAT = "https://us-uat-oauth.jdl.com"
	// OAuthBaseURLEU 欧洲站 OAuth 生产环境。
	OAuthBaseURLEU = "https://eu-oauth.jdl.com"
	// OAuthBaseURLEUUAT 欧洲站 OAuth 预发环境。
	OAuthBaseURLEUUAT = "https://eu-uat-oauth.jdl.com"

	// APIVersion 协议版本，固定 2.0。
	APIVersion = "2.0"

	defaultUserAgent = "jdl-sdk-golang"
	defaultTimeout   = 30 * time.Second
)

// gmt8 平台要求 timestamp 为北京时间，且与服务端时钟偏差不超过 5 分钟。
var gmt8 = time.FixedZone("GMT+8", 8*3600)

// Client 京东物流开放平台客户端，可并发使用。
type Client struct {
	mu sync.RWMutex

	appKey       string
	appSecret    string
	accessToken  string
	refreshToken string
	baseURL      string
	oauthBaseURL string
	domain       string
	algorithm    Algorithm
	httpClient   *http.Client
	userAgent    string
	tokenHook    func(Token)
	now          func() time.Time
}

// NewClient 创建客户端。appKey、appSecret 见【控制台-应用管理-概览】。
//
// ISV 应用、自研商家应用需用 WithAccessToken 传入授权令牌；合作伙伴应用不传，access_token 按空串签名。
// 需要刷新令牌时另配 WithRefreshToken 与 WithOAuthBaseURL。
func NewClient(appKey, appSecret string, opts ...Option) (*Client, error) {
	if appKey == "" || appSecret == "" {
		return nil, ErrMissingCredential
	}
	c := &Client{
		appKey:     appKey,
		appSecret:  appSecret,
		baseURL:    BaseURLProd,
		algorithm:  AlgorithmHMacSHA256,
		httpClient: &http.Client{Timeout: defaultTimeout},
		userAgent:  defaultUserAgent,
		now:        time.Now,
	}
	for _, opt := range opts {
		opt(c)
	}
	if !c.algorithm.Valid() {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedAlgorithm, string(c.algorithm))
	}
	c.baseURL = strings.TrimRight(c.baseURL, "/")
	if c.baseURL == "" {
		return nil, fmt.Errorf("jdl: base url is empty")
	}
	c.oauthBaseURL = strings.TrimRight(c.oauthBaseURL, "/")
	return c, nil
}
