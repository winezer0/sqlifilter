package dataset

import (
	"os"
	"path/filepath"
	"testing"
)

const sampleCSV = `keyword,remark
select,query
union,combine
`

// TestLoad_FromFile 验证从文件路径加载
func TestLoad_FromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "keys.csv")
	if err := os.WriteFile(path, []byte(sampleCSV), 0644); err != nil {
		t.Fatal(err)
	}
	loader := NewLoader(dir)
	keys, err := loader.Load(path)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if len(keys) != 2 {
		t.Errorf("expected 2 keys, got %d", len(keys))
	}
	if keys[0].Keyword != "select" {
		t.Errorf("expected first keyword 'select', got %q", keys[0].Keyword)
	}
}

// TestLoad_Embedded 验证从 embed 加载 mysql 关键字
func TestLoad_Embedded(t *testing.T) {
	loader := NewLoader("")
	keys, err := loader.Load("mysql")
	if err != nil {
		t.Fatalf("load mysql embed failed: %v", err)
	}
	if len(keys) == 0 {
		t.Fatal("expected non-empty embedded keywords")
	}
}

// TestLoad_NotFound 验证不存在时返回错误
func TestLoad_NotFound(t *testing.T) {
	loader := NewLoader(t.TempDir())
	if _, err := loader.Load("nonexistent_db_xyz"); err == nil {
		t.Fatal("expected error for missing source")
	}
}

// TestLoad_DirFallback 验证 dbkeys 目录回退
func TestLoad_DirFallback(t *testing.T) {
	dir := t.TempDir()
	dbkeysDir := filepath.Join(dir, "dbkeys")
	if err := os.MkdirAll(dbkeysDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dbkeysDir, "dbkeys_testdb.csv"), []byte(sampleCSV), 0644); err != nil {
		t.Fatal(err)
	}
	loader := NewLoader(dbkeysDir)
	keys, err := loader.Load("testdb")
	if err != nil {
		t.Fatalf("load from dir failed: %v", err)
	}
	if len(keys) != 2 {
		t.Errorf("expected 2 keys, got %d", len(keys))
	}
}
