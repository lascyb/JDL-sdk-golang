package jdl

import (
	"errors"
	"fmt"
)

var (
	// ErrMissingCredential appKey 或 appSecret 为空。
	ErrMissingCredential = errors.New("jdl: appKey and appSecret are required")
	// ErrUnsupportedAlgorithm 签名算法不受支持。
	ErrUnsupportedAlgorithm = errors.New("jdl: unsupported sign algorithm")
	// ErrMissingDomain 未配置 LOP-DN（对接方案编码）。
	ErrMissingDomain = errors.New("jdl: LOP-DN domain is required")
	// ErrMissingRefreshToken 未配置 refresh_token。
	ErrMissingRefreshToken = errors.New("jdl: refresh_token is required")
	// ErrMissingOAuthBaseURL 未配置 OAuth 域名。
	ErrMissingOAuthBaseURL = errors.New("jdl: oauth base url is required")
)

// APIError 网关返回非 2xx 状态码。
type APIError struct {
	StatusCode int
	Body       []byte
}

func (e *APIError) Error() string {
	return fmt.Sprintf("jdl: http status %d: %s", e.StatusCode, e.Body)
}

// OAuthError OAuth 接口返回业务失败（code != 1000）或 HTTP 非 2xx。
type OAuthError struct {
	Code       int
	Message    string
	StatusCode int
	Body       []byte
}

func (e *OAuthError) Error() string {
	if e.Code != 0 {
		return fmt.Sprintf("jdl: oauth code %d: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("jdl: oauth http status %d: %s", e.StatusCode, e.Body)
}
