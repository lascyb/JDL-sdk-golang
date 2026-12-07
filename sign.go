package jdl

import (
	"bytes"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash"
)

// Algorithm 签名算法，取值与开放平台 algorithm 参数一致。
type Algorithm string

const (
	AlgorithmMD5Salt    Algorithm = "md5-salt"
	AlgorithmHMacMD5    Algorithm = "HMacMD5"
	AlgorithmHMacSHA1   Algorithm = "HMacSHA1"
	AlgorithmHMacSHA256 Algorithm = "HMacSHA256"
	AlgorithmHMacSHA512 Algorithm = "HMacSHA512"
)

// Valid 报告算法是否受支持。
func (a Algorithm) Valid() bool {
	switch a {
	case AlgorithmMD5Salt, AlgorithmHMacMD5, AlgorithmHMacSHA1, AlgorithmHMacSHA256, AlgorithmHMacSHA512:
		return true
	}
	return false
}

// Sign 对签名串 content 计算签名。
// md5-salt 返回小写十六进制；HMac 系列以 secret 为密钥，返回标准 Base64。
func Sign(alg Algorithm, content []byte, secret string) (string, error) {
	switch alg {
	case AlgorithmMD5Salt:
		sum := md5.Sum(content)
		return hex.EncodeToString(sum[:]), nil
	case AlgorithmHMacMD5:
		return hmacBase64(md5.New, content, secret), nil
	case AlgorithmHMacSHA1:
		return hmacBase64(sha1.New, content, secret), nil
	case AlgorithmHMacSHA256:
		return hmacBase64(sha256.New, content, secret), nil
	case AlgorithmHMacSHA512:
		return hmacBase64(sha512.New, content, secret), nil
	}
	return "", fmt.Errorf("%w: %q", ErrUnsupportedAlgorithm, string(alg))
}

func hmacBase64(h func() hash.Hash, content []byte, secret string) string {
	m := hmac.New(h, []byte(secret))
	m.Write(content)
	return base64.StdEncoding.EncodeToString(m.Sum(nil))
}

// buildSignContent 按平台规则拼接签名串：
// secret + access_token{token} + app_key{appKey} + method{path} + param_json{body} + timestamp{ts} + v2.0 + secret
func buildSignContent(secret, token, appKey, path string, body []byte, ts string) []byte {
	var b bytes.Buffer
	b.Grow(2*len(secret) + len(token) + len(appKey) + len(path) + len(body) + len(ts) + 64)
	b.WriteString(secret)
	b.WriteString("access_token")
	b.WriteString(token)
	b.WriteString("app_key")
	b.WriteString(appKey)
	b.WriteString("method")
	b.WriteString(path)
	b.WriteString("param_json")
	b.Write(body)
	b.WriteString("timestamp")
	b.WriteString(ts)
	b.WriteString("v")
	b.WriteString(APIVersion)
	b.WriteString(secret)
	return b.Bytes()
}
