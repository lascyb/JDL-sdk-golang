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
)

// APIError 网关返回非 2xx 状态码。
type APIError struct {
	StatusCode int
	Body       []byte
}

func (e *APIError) Error() string {
	return fmt.Sprintf("jdl: http status %d: %s", e.StatusCode, e.Body)
}
