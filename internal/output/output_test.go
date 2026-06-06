package output

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestResolve_UsesDefaultDir 验证默认输出到 result 目录
func TestResolve_UsesDefaultDir(t *testing.T) {
	opts := Options{
		Format:     "csv",
		ReqContent: "GET / HTTP/1.1\nHost: 127.0.0.1:5000\n\n",
		SSL:        false,
		DefaultName: func(_ string, _ bool) string {
			return "http_127.0.0.1_5000_"
		},
		ResultDir: "result",
	}
	got, err := Resolve(opts)
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}
	if !strings.HasPrefix(got, "result"+string(os.PathSeparator)) {
		t.Errorf("expected result dir prefix, got %q", got)
	}
	if !strings.HasSuffix(got, ".csv") {
		t.Errorf("expected .csv suffix, got %q", got)
	}
}

// TestResolve_ExplicitPath 验证显式指定路径
func TestResolve_ExplicitPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "explicit.csv")
	opts := Options{OutputFile: path, Format: "csv"}
	got, err := Resolve(opts)
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}
	if got != path {
		t.Errorf("expected %q, got %q", path, got)
	}
}

// TestResolve_AddsTimestamp 验证自动添加时间戳避免覆盖
func TestResolve_AddsTimestamp(t *testing.T) {
	opts := Options{
		Format:     "csv",
		ReqContent: "GET / HTTP/1.1\nHost: example.com\n\n",
		SSL:        false,
		DefaultName: func(_ string, _ bool) string {
			return "http_example.com_"
		},
		ResultDir: t.TempDir(),
	}
	got1, err := Resolve(opts)
	if err != nil {
		t.Fatal(err)
	}
	// 等待 1.1 秒，确保时间戳不同
	time.Sleep(1100 * time.Millisecond)
	got2, err := Resolve(opts)
	if err != nil {
		t.Fatal(err)
	}
	if got1 == got2 {
		t.Errorf("expected different timestamps, got same: %q", got1)
	}
	// 验证路径中包含时间戳格式
	for _, p := range []string{got1, got2} {
		if !strings.Contains(p, "_") {
			t.Errorf("expected timestamp in path, got %q", p)
		}
	}
}

// TestSave 验证 Save 完整流程
func TestSave(t *testing.T) {
	dir := t.TempDir()
	opts := Options{
		Format:     "csv",
		ReqContent: "GET / HTTP/1.1\nHost: example.com\n\n",
		SSL:        false,
		DefaultName: func(_ string, _ bool) string {
			return "http_example.com_"
		},
		ResultDir: dir,
	}
	got, err := Save(opts, nil)
	if err != nil {
		t.Fatalf("save failed: %v", err)
	}
	if _, err := os.Stat(got); err != nil {
		t.Errorf("expected output file to exist: %v", err)
	}
}
