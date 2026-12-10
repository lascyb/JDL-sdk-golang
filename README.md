# JDL-sdk-golang

京东物流开放平台（LOP）Go 基础 SDK。负责组织 URL 参数、计算签名、发送请求，业务报文按各接口的 API 文档自行组织。

协议依据：[非SDK调用API（开发者→JDL）](https://iopen.jdl.com/us/#/devSupport/163116)

## 安装

```shell
go get github.com/lascyb/JDL-sdk-golang
```

要求 Go 1.21 及以上，无第三方依赖。

## 快速开始

```go
package main

import (
	"context"
	"log"

	jdl "github.com/lascyb/JDL-sdk-golang"
)

func main() {
	client, err := jdl.NewClient("yourAppKey", "yourAppSecret",
		jdl.WithBaseURL(jdl.BaseURLProd),
		jdl.WithDomain("JD_FOP_Overseas_Warehouse"), // LOP-DN，对接方案编码
		jdl.WithAccessToken("yourAccessToken"),
	)
	if err != nil {
		log.Fatal(err)
	}

	req := []map[string]any{{
		"customerBillCode": "order-001",
		"warehouseCode":    "WMS0001",
	}}
	var resp map[string]any
	if err := client.Do(context.Background(), "/fop/service/deliveryInstock", req, &resp); err != nil {
		log.Fatal(err)
	}
	log.Println(resp)
}
```

`Client` 可并发使用，建议全局复用一个实例。

## NewClient 与选项

```go
func NewClient(appKey, appSecret string, opts ...Option) (*Client, error)
```

`appKey`、`appSecret` 在【控制台-应用管理-概览】中查看，任一为空时返回 `ErrMissingCredential`。

| 选项 | 说明 | 默认值 |
| --- | --- | --- |
| `WithBaseURL(url)` | 网关地址 | `BaseURLProd` |
| `WithDomain(dn)` | 默认 `LOP-DN`，见【控制台-应用管理-对接方案】 | 无，调用时必须有值 |
| `WithAccessToken(token)` | 默认 `access_token` | 空串 |
| `WithRefreshToken(token)` | `refresh_token`，供 `RefreshToken` 使用 | 空串 |
| `WithOAuthBaseURL(url)` | OAuth 授权域名，与业务网关相互独立 | 无，刷新时必须有值 |
| `WithTokenHook(fn)` | 刷新成功后回调，便于落盘新令牌 | 无 |
| `WithAlgorithm(alg)` | 签名算法 | `HMacSHA256` |
| `WithHTTPClient(hc)` | 替换底层 `*http.Client` | 超时 30s |
| `WithTimeout(d)` | 请求超时，复制当前 `http.Client` 后修改，不影响调用方传入的实例 | 30s |
| `WithUserAgent(ua)` | User-Agent | `jdl-sdk-golang` |

选项按顺序生效。`WithHTTPClient` 和 `WithTimeout` 同时使用时，把 `WithTimeout` 放在后面。

### 环境域名

| 常量 | 地址 |
| --- | --- |
| `BaseURLProd` | `https://api.jdl.com` |
| `BaseURLUAT` | `https://uat-api.jdl.com` |
| `BaseURLIntl` | `https://intl-api.jdl.com` |

实际地址以【能力中心-对接方案-API 文档-请求地址】为准，其他地址用 `WithBaseURL` 传入。

### OAuth 域名（国际站）

| 常量 | 地址 |
| --- | --- |
| `OAuthBaseURLUS` | `https://us-oauth.jdl.com` |
| `OAuthBaseURLUSUAT` | `https://us-uat-oauth.jdl.com` |
| `OAuthBaseURLEU` | `https://eu-oauth.jdl.com` |
| `OAuthBaseURLEUUAT` | `https://eu-uat-oauth.jdl.com` |

## 应用类型

**ISV 应用、自研商家应用**：传入用户授权后得到的 `access_token`。

```go
client, _ := jdl.NewClient(appKey, appSecret,
	jdl.WithDomain("JD_FOP_Overseas_Warehouse"),
	jdl.WithAccessToken(accessToken),
)
```

**合作伙伴应用**：不传 `WithAccessToken`，SDK 按平台要求以空串参与签名。

```go
client, _ := jdl.NewClient(appKey, appSecret, jdl.WithDomain("JD_FOP_Overseas_Warehouse"))
```

## 刷新 access_token

国际站通过 OAuth 域名的 `/oauth/refresh` 刷新，与业务 `Do` 网关分离。SDK 只提供显式刷新，不会在 `Do` 失败时自动重试。

```go
client, err := jdl.NewClient(appKey, appSecret,
	jdl.WithAccessToken(accessToken),
	jdl.WithRefreshToken(refreshToken),
	jdl.WithOAuthBaseURL(jdl.OAuthBaseURLUS),
	jdl.WithTokenHook(func(tok jdl.Token) {
		// 持久化 tok.AccessToken / tok.RefreshToken
	}),
)
if err != nil {
	log.Fatal(err)
}

tok, err := client.RefreshToken(context.Background())
if err != nil {
	log.Fatal(err)
}
log.Println(tok.AccessExpire, tok.RefreshExpire)
```

平台约定：

- 生产环境 `access_token` 约 1 年，`refresh_token` 约 1 年 1 个月（预发更短）。
- 临过期超过 10 天调用刷新会原样返回旧令牌；临过期 10 天内才会延期并换新 `refresh_token`（原 `refresh_token` 失效）。
- `refresh_token` 过期后只能重新授权。

也可用 `AccessToken` / `RefreshTokenValue` / `SetAccessToken` / `SetRefreshToken` 读写内存中的令牌。

## 调用接口

```go
func (c *Client) Do(ctx context.Context, path string, req, resp any, opts ...CallOption) error
func (c *Client) DoRaw(ctx context.Context, path string, body []byte, opts ...CallOption) ([]byte, error)
```

- `path` 是 API 文档中的调用路径，例如 `/fop/service/deliveryInstock`。
- `Do` 的 `req` 为 `[]byte`、`string` 或 `json.RawMessage` 时原样发送；为 `nil` 时发送 `{}`；其他类型经 `json.Marshal` 编码。`resp` 不为 `nil` 时把响应 JSON 解码进去。
- `DoRaw` 直接发送原始 JSON，返回原始响应体，适合自己控制序列化或响应结构不固定的接口。
- 参与签名的 body 与实际发送的 body 是同一份字节。

```go
raw, err := client.DoRaw(ctx, "/fop/goods/getAllCategoryTree", []byte(`{"customerCode":"KH20000000073"}`))
```

### 单次调用覆盖参数

同一个应用对接多个方案或代多个商家调用时，可按次覆盖 `LOP-DN` 和 `access_token`：

```go
err := client.Do(ctx, path, req, &resp,
	jdl.WithCallDomain("ECAP"),
	jdl.WithCallAccessToken(merchantToken),
)
```

## 签名算法

| 常量 | 平台取值 | 输出编码 |
| --- | --- | --- |
| `AlgorithmHMacSHA256`（默认） | `HMacSHA256` | Base64 |
| `AlgorithmHMacSHA512` | `HMacSHA512` | Base64 |
| `AlgorithmHMacSHA1` | `HMacSHA1` | Base64 |
| `AlgorithmHMacMD5` | `HMacMD5` | Base64 |
| `AlgorithmMD5Salt` | `md5-salt` | 小写十六进制 |

平台支持的 `sm3-salt` 需要国密库，本 SDK 不支持，传入时返回 `ErrUnsupportedAlgorithm`。

签名串：

```text
app_secret + "access_token" + access_token + "app_key" + app_key + "method" + path
  + "param_json" + body + "timestamp" + timestamp + "v" + "2.0" + app_secret
```

`timestamp` 始终按北京时间（GMT+8）生成，与服务器本地时区无关；平台要求与北京时间偏差不超过 5 分钟，请保证服务器时钟准确。

需要自行校验签名时可调用导出函数：

```go
sign, err := jdl.Sign(jdl.AlgorithmHMacSHA256, content, appSecret)
```

## 错误处理

| 错误 | 场景 |
| --- | --- |
| `ErrMissingCredential` | `appKey` 或 `appSecret` 为空 |
| `ErrUnsupportedAlgorithm` | 签名算法不在上表中 |
| `ErrMissingDomain` | 调用时没有 `LOP-DN` |
| `ErrMissingRefreshToken` | 刷新时未配置 `refresh_token` |
| `ErrMissingOAuthBaseURL` | 刷新时未配置 OAuth 域名 |
| `*APIError` | 业务网关返回非 2xx，含 `StatusCode` 和原始 `Body` |
| `*OAuthError` | OAuth 刷新失败：业务码非 1000 或 HTTP 非 2xx |

```go
var apiErr *jdl.APIError
if errors.As(err, &apiErr) {
	log.Printf("status=%d body=%s", apiErr.StatusCode, apiErr.Body)
}

var oauthErr *jdl.OAuthError
if errors.As(err, &oauthErr) {
	log.Printf("oauth code=%d msg=%s", oauthErr.Code, oauthErr.Message)
}
```

HTTP 200 时的业务错误码因接口而异，SDK 不解析，请按接口文档检查 `resp`。

## License

[Apache-2.0](LICENSE)
