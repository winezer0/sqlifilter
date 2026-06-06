package embeds

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGetEmbeddedDBKeys_MySQL 验证内嵌的 MySQL 关键字
func TestGetEmbeddedDBKeys_MySQL(t *testing.T) {
	data, err := GetEmbeddedDBKeys("mysql")
	if err != nil {
		t.Fatalf("get mysql embed failed: %v", err)
	}
	if !strings.Contains(string(data), "keyword") {
		t.Errorf("expected header in embedded csv, got %s", string(data[:50]))
	}
}

// TestGetEmbeddedDBKeys_NotFound 验证未知类型返回错误
func TestGetEmbeddedDBKeys_NotFound(t *testing.T) {
	if _, err := GetEmbeddedDBKeys("nonexistent_db"); err == nil {
		t.Fatal("expected error for missing embed")
	}
}

// TestListEmbeddedDBKeys 验证能列出已嵌入文件
func TestListEmbeddedDBKeys(t *testing.T) {
	files, err := ListEmbeddedDBKeys()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("expected non-empty embed list")
	}
	for _, f := range files {
		if !strings.HasPrefix(f, "dbkeys_") {
			t.Errorf("unexpected file name: %q", f)
		}
	}
}

// TestGenerateDBKeysFiles 验证文件生成
func TestGenerateDBKeysFiles(t *testing.T) {
	dir := t.TempDir()
	if err := GenerateDBKeysFiles(dir); err != nil {
		t.Fatalf("generate failed: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("expected generated files")
	}
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), "dbkeys_") {
			t.Errorf("unexpected file: %q", e.Name())
		}
		// 验证非空
		info, _ := e.Info()
		if info.Size() == 0 {
			t.Errorf("file %s is empty", e.Name())
		}
		_ = filepath.Join(dir, e.Name())
	}
}
