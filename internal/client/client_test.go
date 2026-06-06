package client

import (
	"testing"
	"time"
)

// TestNew_Default 验证默认构造
func TestNew_Default(t *testing.T) {
	c, err := New(Config{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("new client failed: %v", err)
	}
	if c == nil {
		t.Fatal("expected non-nil client")
	}
}

// TestNew_InvalidProxy 验证非法代理 URL 报错
func TestNew_InvalidProxy(t *testing.T) {
	if _, err := New(Config{
		Timeout: time.Second,
		Proxy:   "://invalid",
	}); err == nil {
		t.Fatal("expected error for invalid proxy")
	}
}

// TestNew_ValidProxy 验证合法代理
func TestNew_ValidProxy(t *testing.T) {
	c, err := New(Config{
		Timeout: time.Second,
		Proxy:   "http://127.0.0.1:8080",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c == nil {
		t.Fatal("expected non-nil client")
	}
}

// TestNew_Socks5Proxy 验证 SOCKS5 代理 URL
func TestNew_Socks5Proxy(t *testing.T) {
	c, err := New(Config{
		Timeout: time.Second,
		Proxy:   "socks5://127.0.0.1:1080",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c == nil {
		t.Fatal("expected non-nil client")
	}
}
