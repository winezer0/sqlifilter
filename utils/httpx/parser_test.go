package httpx

import (
	"strings"
	"testing"
)

const sampleRequest = `GET /api/test?id=$KEYWORD$ HTTP/1.1
Host: 127.0.0.1:5000
User-Agent: sqlichecker/1.0
Accept: */*

`

// TestParseRequest_OK 验证正常解析
func TestParseRequest_OK(t *testing.T) {
	parsed, err := ParseRequest(sampleRequest, false)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if parsed.Method != "GET" {
		t.Errorf("expected method GET, got %q", parsed.Method)
	}
	if parsed.Host != "127.0.0.1:5000" {
		t.Errorf("expected host 127.0.0.1:5000, got %q", parsed.Host)
	}
	if parsed.Scheme != "http" {
		t.Errorf("expected scheme http, got %q", parsed.Scheme)
	}
	if !strings.Contains(parsed.Path, "$KEYWORD$") {
		t.Errorf("expected path to contain placeholder, got %q", parsed.Path)
	}
}

// TestParseRequest_SSL 验证 SSL 标志切换 scheme
func TestParseRequest_SSL(t *testing.T) {
	parsed, err := ParseRequest(sampleRequest, true)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if parsed.Scheme != "https" {
		t.Errorf("expected https, got %q", parsed.Scheme)
	}
}

// TestParseRequest_Empty 验证空请求报错
func TestParseRequest_Empty(t *testing.T) {
	if _, err := ParseRequest("", false); err == nil {
		t.Fatal("expected error for empty request")
	}
}

// TestParseRequest_MissingHost 验证缺少 Host 头时报错
func TestParseRequest_MissingHost(t *testing.T) {
	req := `GET / HTTP/1.1

`
	if _, err := ParseRequest(req, false); err == nil {
		t.Fatal("expected error for missing host")
	}
}

// TestParseRequest_InvalidRequestLine 验证错误请求行
func TestParseRequest_InvalidRequestLine(t *testing.T) {
	req := `INVALID
Host: 127.0.0.1

`
	if _, err := ParseRequest(req, false); err == nil {
		t.Fatal("expected error for invalid request line")
	}
}

// TestExtractHost_CaseInsensitive 验证 Host 头大小写不敏感
func TestExtractHost_CaseInsensitive(t *testing.T) {
	req := `GET / HTTP/1.1
host: example.com

`
	parsed, err := ParseRequest(req, false)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if parsed.Host != "example.com" {
		t.Errorf("expected example.com, got %q", parsed.Host)
	}
}

// TestEncodePath 验证路径中的空格被编码
func TestEncodePath(t *testing.T) {
	got := EncodePath("/api/test value")
	want := "/api/test%20value"
	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}
