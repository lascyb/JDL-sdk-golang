package jdl

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Do 调用接口。path 为 API 文档中的调用路径，如 /fop/service/deliveryInstock。
//
// req 为 []byte、string 或 json.RawMessage 时原样作为 body，其他类型经 json.Marshal 编码。
// resp 不为 nil 时把响应 JSON 解码到 resp。
func (c *Client) Do(ctx context.Context, path string, req, resp any, opts ...CallOption) error {
	body, err := marshalBody(req)
	if err != nil {
		return err
	}
	raw, err := c.DoRaw(ctx, path, body, opts...)
	if err != nil {
		return err
	}
	if resp == nil {
		return nil
	}
	if err := json.Unmarshal(raw, resp); err != nil {
		return fmt.Errorf("jdl: decode response: %w", err)
	}
	return nil
}

// DoRaw 以原始 JSON body 调用接口，返回原始响应体。
// 签名使用的 body 与发送的 body 是同一份字节。
func (c *Client) DoRaw(ctx context.Context, path string, body []byte, opts ...CallOption) ([]byte, error) {
	c.mu.RLock()
	cc := callConfig{domain: c.domain, accessToken: c.accessToken}
	appKey := c.appKey
	appSecret := c.appSecret
	baseURL := c.baseURL
	algorithm := c.algorithm
	httpClient := c.httpClient
	userAgent := c.userAgent
	now := c.now
	c.mu.RUnlock()

	for _, opt := range opts {
		opt(&cc)
	}
	if cc.domain == "" {
		return nil, ErrMissingDomain
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	timestamp := now().In(gmt8).Format("2006-01-02 15:04:05")
	content := buildSignContent(appSecret, cc.accessToken, appKey, path, body, timestamp)
	sign, err := Sign(algorithm, content, appSecret)
	if err != nil {
		return nil, err
	}

	query := url.Values{}
	query.Set("LOP-DN", cc.domain)
	query.Set("app_key", appKey)
	query.Set("access_token", cc.accessToken)
	query.Set("timestamp", timestamp)
	query.Set("v", APIVersion)
	query.Set("sign", sign)
	query.Set("algorithm", string(algorithm))

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+path+"?"+query.Encode(), bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("jdl: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json;charset=utf-8")
	httpReq.Header.Set("lop-tz", "8")
	httpReq.Header.Set("User-Agent", userAgent)

	httpResp, err := httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("jdl: send request: %w", err)
	}
	defer httpResp.Body.Close()

	raw, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("jdl: read response: %w", err)
	}
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, &APIError{StatusCode: httpResp.StatusCode, Body: raw}
	}
	return raw, nil
}

func marshalBody(req any) ([]byte, error) {
	switch v := req.(type) {
	case nil:
		return []byte("{}"), nil
	case []byte:
		return v, nil
	case json.RawMessage:
		return v, nil
	case string:
		return []byte(v), nil
	}
	b, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("jdl: encode request: %w", err)
	}
	return b, nil
}
