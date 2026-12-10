package jdl

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewClientValidation(t *testing.T) {
	if _, err := NewClient("", "s"); !errors.Is(err, ErrMissingCredential) {
		t.Fatalf("empty appKey: err = %v", err)
	}
	if _, err := NewClient("k", ""); !errors.Is(err, ErrMissingCredential) {
		t.Fatalf("empty appSecret: err = %v", err)
	}
	if _, err := NewClient("k", "s", WithAlgorithm("bad")); !errors.Is(err, ErrUnsupportedAlgorithm) {
		t.Fatalf("bad algorithm: err = %v", err)
	}
}

func TestNewClientDefaults(t *testing.T) {
	c, err := NewClient("k", "s")
	if err != nil {
		t.Fatal(err)
	}
	if c.baseURL != BaseURLProd || c.algorithm != AlgorithmHMacSHA256 || c.userAgent != "jdl-sdk-golang" {
		t.Fatalf("unexpected defaults: %+v", c)
	}
	if c.httpClient.Timeout != 30*time.Second {
		t.Fatalf("timeout = %v", c.httpClient.Timeout)
	}

	hc := &http.Client{}
	c, err = NewClient("k", "s", WithHTTPClient(hc), WithTimeout(time.Second), WithBaseURL(BaseURLUAT+"/"))
	if err != nil {
		t.Fatal(err)
	}
	if hc.Timeout != 0 || c.httpClient.Timeout != time.Second {
		t.Fatalf("WithTimeout must not mutate caller's client")
	}
	if c.baseURL != BaseURLUAT {
		t.Fatalf("baseURL = %s", c.baseURL)
	}
}

type captured struct {
	method, path string
	query        map[string]string
	header       http.Header
	body         string
}

func newTestServer(t *testing.T, status int, resp string, got *captured) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got.method, got.path, got.header, got.body = r.Method, r.URL.Path, r.Header, string(b)
		got.query = map[string]string{}
		for k, v := range r.URL.Query() {
			got.query[k] = v[0]
		}
		w.WriteHeader(status)
		io.WriteString(w, resp)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func fixedNow() time.Time {
	return time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
}

func TestDoSignsRequest(t *testing.T) {
	for _, alg := range []Algorithm{AlgorithmMD5Salt, AlgorithmHMacSHA1, AlgorithmHMacSHA512} {
		t.Run(string(alg), func(t *testing.T) {
			var got captured
			srv := newTestServer(t, http.StatusOK, `{"code":0,"msg":"ok"}`, &got)
			c, err := NewClient("key", "secret",
				WithBaseURL(srv.URL), WithDomain("JD_FOP_Overseas_Warehouse"),
				WithAccessToken("token"), WithAlgorithm(alg))
			if err != nil {
				t.Fatal(err)
			}
			c.now = fixedNow

			var resp struct {
				Code int    `json:"code"`
				Msg  string `json:"msg"`
			}
			req := []map[string]any{{"sku": "A1", "quantity": 1}}
			if err := c.Do(context.Background(), "/fop/service/deliveryInstock", req, &resp); err != nil {
				t.Fatal(err)
			}
			if resp.Msg != "ok" {
				t.Fatalf("resp = %+v", resp)
			}

			if got.method != http.MethodPost || got.path != "/fop/service/deliveryInstock" {
				t.Fatalf("method/path = %s %s", got.method, got.path)
			}
			wantBody := `[{"quantity":1,"sku":"A1"}]`
			if got.body != wantBody {
				t.Fatalf("body = %s", got.body)
			}
			// 2020-01-01 00:00 UTC 对应北京时间 08:00
			wantQuery := map[string]string{
				"LOP-DN":       "JD_FOP_Overseas_Warehouse",
				"app_key":      "key",
				"access_token": "token",
				"timestamp":    "2020-01-01 08:00:00",
				"v":            "2.0",
				"algorithm":    string(alg),
			}
			for k, v := range wantQuery {
				if got.query[k] != v {
					t.Fatalf("query %s = %q, want %q", k, got.query[k], v)
				}
			}
			wantSign, _ := Sign(alg, buildSignContent("secret", "token", "key", got.path, []byte(got.body), got.query["timestamp"]), "secret")
			if got.query["sign"] != wantSign {
				t.Fatalf("sign = %s, want %s", got.query["sign"], wantSign)
			}
			if got.header.Get("lop-tz") != "8" || got.header.Get("User-Agent") != "jdl-sdk-golang" ||
				got.header.Get("Content-Type") != "application/json;charset=utf-8" {
				t.Fatalf("header = %v", got.header)
			}
		})
	}
}

func TestDoPartnerAppAndCallOptions(t *testing.T) {
	var got captured
	srv := newTestServer(t, http.StatusOK, `{}`, &got)
	c, err := NewClient("key", "secret", WithBaseURL(srv.URL), WithDomain("D1"))
	if err != nil {
		t.Fatal(err)
	}
	c.now = fixedNow

	if _, err := c.DoRaw(context.Background(), "/p", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if v, ok := got.query["access_token"]; !ok || v != "" {
		t.Fatalf("partner app access_token = %q, present=%v", v, ok)
	}
	if got.query["algorithm"] != string(AlgorithmHMacSHA256) {
		t.Fatalf("default algorithm = %s", got.query["algorithm"])
	}
	wantSign, _ := Sign(AlgorithmHMacSHA256, buildSignContent("secret", "", "key", "/p", []byte(`{}`), "2020-01-01 08:00:00"), "secret")
	if got.query["sign"] != wantSign {
		t.Fatalf("partner sign = %s, want %s", got.query["sign"], wantSign)
	}

	if _, err := c.DoRaw(context.Background(), "/p", []byte(`{}`), WithCallDomain("D2"), WithCallAccessToken("T2")); err != nil {
		t.Fatal(err)
	}
	if got.query["LOP-DN"] != "D2" || got.query["access_token"] != "T2" {
		t.Fatalf("call options not applied: %v", got.query)
	}
}

func TestDoErrors(t *testing.T) {
	var got captured
	srv := newTestServer(t, http.StatusBadGateway, `gateway error`, &got)
	c, err := NewClient("key", "secret", WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}

	if err := c.Do(context.Background(), "/p", nil, nil); !errors.Is(err, ErrMissingDomain) {
		t.Fatalf("missing domain: err = %v", err)
	}

	err = c.Do(context.Background(), "/p", nil, nil, WithCallDomain("D"))
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusBadGateway || string(apiErr.Body) != "gateway error" {
		t.Fatalf("apiErr = %+v", apiErr)
	}
}
