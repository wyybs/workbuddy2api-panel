package server

import (
	"strings"
	"testing"
)

// TestUnwrapEmbeddedHTTPRequest 钉住「客户端把整个 HTTP 请求塞进 body」的兼容层。
//
// 现场（2026-12-09）：WorkBuddy 5.12.3 在 HTTP 代理里填了网关地址后，发出的 body 是
//
//	POST http://192.168.2.22:7863/v1/chat/completions HTTP/1.1\r\nHost: ...\r\n\r\n{json}
//
// 网关此前一律回 400 "request body is not valid JSON"。
func TestUnwrapEmbeddedHTTPRequest(t *testing.T) {
	const jsonBody = `{"model":"cn:deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}]}`

	crlf := "POST http://192.168.2.22:7863/v1/chat/completions HTTP/1.1\r\n" +
		"Host: 192.168.2.22:7863\r\n" +
		"Content-Type: application/json\r\n" +
		"\r\n" + jsonBody

	lf := "POST http://192.168.2.22:7863/v1/chat/completions HTTP/1.1\n" +
		"Host: 192.168.2.22:7863\n" +
		"\n" + jsonBody

	t.Run("CRLF 封装被剥离", func(t *testing.T) {
		got := string(unwrapEmbeddedHTTPRequest([]byte(crlf)))
		if got != jsonBody {
			t.Fatalf("got %q want %q", got, jsonBody)
		}
	})

	t.Run("LF 封装被剥离", func(t *testing.T) {
		got := string(unwrapEmbeddedHTTPRequest([]byte(lf)))
		if got != jsonBody {
			t.Fatalf("got %q want %q", got, jsonBody)
		}
	})

	t.Run("https 与方法变体同样识别", func(t *testing.T) {
		for _, m := range []string{"GET ", "PUT ", "PATCH ", "DELETE "} {
			raw := m + "https://example.com/v1/x HTTP/1.1\r\n\r\n" + jsonBody
			if got := string(unwrapEmbeddedHTTPRequest([]byte(raw))); got != jsonBody {
				t.Fatalf("method %s: got %q", m, got)
			}
		}
	})

	t.Run("正常 JSON 不被误剥", func(t *testing.T) {
		for _, s := range []string{
			jsonBody,
			`{"a":1}`,
			`["x"]`,
			`POST is a word in plain text`, // 方法词但后面不是 URL
			`POST http://x` + "\r\n\r\n" + `not-json`, // 剥了但内容仍非 JSON（交给后续解析报错）
		} {
			got := string(unwrapEmbeddedHTTPRequest([]byte(s)))
			if s == `POST http://x`+"\r\n\r\n"+`not-json` {
				if got != "not-json" {
					t.Fatalf("expected unwrap to happen: %q", got)
				}
				continue
			}
			if got != s {
				t.Fatalf("should not modify %q, got %q", s, got)
			}
		}
	})

	t.Run("无分隔符时原样返回", func(t *testing.T) {
		raw := "POST http://host/path"
		if got := string(unwrapEmbeddedHTTPRequest([]byte(raw))); got != raw {
			t.Fatalf("got %q want %q", got, raw)
		}
	})

	t.Run("空 body 安全", func(t *testing.T) {
		if got := unwrapEmbeddedHTTPRequest(nil); len(got) != 0 {
			t.Fatalf("got %q", got)
		}
	})

	t.Run("超长方法行不会越界", func(t *testing.T) {
		raw := "POST http://" + strings.Repeat("a", 5000)
		_ = unwrapEmbeddedHTTPRequest([]byte(raw)) // 只需不 panic
	})
}
