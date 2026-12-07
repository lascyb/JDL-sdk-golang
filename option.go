package jdl

import (
	"net/http"
	"time"
)

// Option 配置 Client。
type Option func(*Client)

// WithAccessToken 设置默认 access_token（ISV 应用、自研商家应用）。
func WithAccessToken(token string) Option {
	return func(c *Client) { c.accessToken = token }
}

// WithBaseURL 设置网关地址，如 BaseURLProd、BaseURLUAT、BaseURLIntl。
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = baseURL }
}

// WithDomain 设置默认 LOP-DN（对接方案编码），见【控制台-应用管理-对接方案】。
func WithDomain(domain string) Option {
	return func(c *Client) { c.domain = domain }
}

// WithAlgorithm 设置签名算法，默认 HMacSHA256。
func WithAlgorithm(alg Algorithm) Option {
	return func(c *Client) { c.algorithm = alg }
}

// WithHTTPClient 替换底层 http.Client。传 nil 时忽略。
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithTimeout 设置请求超时。会复制当前 http.Client，不修改调用方传入的实例。
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		hc := *c.httpClient
		hc.Timeout = d
		c.httpClient = &hc
	}
}

// WithUserAgent 设置 User-Agent，默认 lop-http/go。
func WithUserAgent(ua string) Option {
	return func(c *Client) { c.userAgent = ua }
}

// CallOption 覆盖单次调用的参数。
type CallOption func(*callConfig)

type callConfig struct {
	domain      string
	accessToken string
}

// WithCallDomain 覆盖本次调用的 LOP-DN。
func WithCallDomain(domain string) CallOption {
	return func(cc *callConfig) { cc.domain = domain }
}

// WithCallAccessToken 覆盖本次调用的 access_token，用于一个应用代多个商家调用。
func WithCallAccessToken(token string) CallOption {
	return func(cc *callConfig) { cc.accessToken = token }
}
