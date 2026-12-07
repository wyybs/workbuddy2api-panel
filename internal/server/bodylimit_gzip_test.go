package server

import (
	"bytes"
	"compress/gzip"
	"net/http/httptest"
	"strings"
	"testing"
)

// gzipBytes 把字符串压成 gzip（模拟 WorkBuddy 5.12.3 起对大 body 的自动压缩）。
func gzipBytes(t *testing.T, s string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write([]byte(s)); err != nil {
		t.Fatalf("gzip write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	return buf.Bytes()
}

func TestDecodeBody(t *testing.T) {
	const payload = `{"model":"cn:deepseek-v4.1-flash","messages":[{"role":"user","content":"hi"}]}`
	const limit = int64(1 << 20)

	t.Run("identity 原样返回", func(t *testing.T) {
		for _, enc := range []string{"", "identity", "IDENTITY"} {
			got, err := decodeBody([]byte(payload), enc, limit)
			if err != nil {
				t.Fatalf("encoding %q: unexpected err %v", enc, err)
			}
			if string(got) != payload {
				t.Fatalf("encoding %q: got %q", enc, got)
			}
		}
	})

	t.Run("gzip 解压还原", func(t *testing.T) {
		got, err := decodeBody(gzipBytes(t, payload), "gzip", limit)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if string(got) != payload {
			t.Fatalf("got %q want %q", got, payload)
		}
	})

	t.Run("x-gzip 别名与大小写", func(t *testing.T) {
		for _, enc := range []string{"x-gzip", "X-Gzip", "GZIP"} {
			if _, err := decodeBody(gzipBytes(t, payload), enc, limit); err != nil {
				t.Fatalf("encoding %q: %v", enc, err)
			}
		}
	})

	t.Run("损坏的 gzip 回错误而不是当 JSON", func(t *testing.T) {
		_, err := decodeBody([]byte("\x1f\x8bnot-really-gzip"), "gzip", limit)
		if err == nil {
			t.Fatal("expected error for broken gzip")
		}
		if !strings.Contains(err.Error(), "gzip") {
			t.Fatalf("error should mention gzip: %v", err)
		}
	})

	t.Run("不支持的编码要点名编码", func(t *testing.T) {
		_, err := decodeBody([]byte("x"), "br", limit)
		if err == nil {
			t.Fatal("expected error for br")
		}
		if !strings.Contains(err.Error(), "unsupported Content-Encoding") {
			t.Fatalf("error should name unsupported encoding: %v", err)
		}
	})

	t.Run("解压后仍受上限约束", func(t *testing.T) {
		big := strings.Repeat("a", 4096)
		_, err := decodeBody(gzipBytes(t, big), "gzip", 1024)
		if err == nil {
			t.Fatal("expected too-large error")
		}
		if !err.TooLarge {
			t.Fatalf("want TooLarge=true, got %+v", err)
		}
	})
}

// TestReadBodyGzipEndToEnd 走完整的 Handler.readBody 路径，钉住「压缩体不再被判成非 JSON」。
func TestReadBodyGzipEndToEnd(t *testing.T) {
	const payload = `{"model":"cn:deepseek-v4.1-flash","messages":[]}`
	h := &Handler{cfg: Config{MaxPayloadBytes: 1 << 20}}

	req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewReader(gzipBytes(t, payload)))
	req.Header.Set("Content-Encoding", "gzip")

	body, err := h.readBody(httptest.NewRecorder(), req)
	if err != nil {
		t.Fatalf("readBody(gzip): %v", err)
	}
	if string(body) != payload {
		t.Fatalf("got %q want %q", body, payload)
	}
}
