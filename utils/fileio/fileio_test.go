package fileio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestReadFile_Small 验证小文件正常读取
func TestReadFile_Small(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "small.txt")
	if err := os.WriteFile(path, []byte("hello\nworld\n"), 0644); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(path)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if !strings.Contains(got, "hello") {
		t.Errorf("expected content, got %q", got)
	}
}

// TestReadFile_Large 验证大于 64KB 的文件也能读取
func TestReadFile_Large(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "large.txt")
	// 生成 200KB 内容
	content := strings.Repeat("abcdefgh", 25*1024) // 200KB
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(path)
	if err != nil {
		t.Fatalf("read large file failed: %v", err)
	}
	if len(got) < 100*1024 {
		t.Errorf("expected >100KB content, got %d bytes", len(got))
	}
}

// TestReadFile_NotFound 验证文件不存在时报错
func TestReadFile_NotFound(t *testing.T) {
	if _, err := ReadFile("nonexistent-file-xyz.txt"); err == nil {
		t.Fatal("expected error for missing file")
	}
}
