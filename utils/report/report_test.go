package report

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSaveResults_CSV 验证 CSV 写入
func TestSaveResults_CSV(t *testing.T) {
	results := []TestResult{
		{Keyword: "select", KeyLength: 6, Result: true, Filtered: false, RespTime: 0.1, RespLength: 50, Timestamp: "2026-01-01T00:00:00Z"},
		{Keyword: "union", KeyLength: 5, Result: false, Filtered: true, RespTime: 0.2, RespLength: 30, Timestamp: "2026-01-01T00:00:01Z"},
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "out.csv")
	if err := SaveResults(results, path, "csv"); err != nil {
		t.Fatalf("save csv failed: %v", err)
	}

	// 读取并校验
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 { // header + 2 rows
		t.Errorf("expected 3 rows, got %d", len(rows))
	}
	if rows[1][0] != "select" {
		t.Errorf("expected first row keyword 'select', got %q", rows[1][0])
	}
}

// TestSaveResults_JSON 验证 JSON 写入
func TestSaveResults_JSON(t *testing.T) {
	results := []TestResult{
		{Keyword: "select", KeyLength: 6, Result: true, Filtered: false, RespTime: 0.1, RespLength: 50, Timestamp: "2026-01-01T00:00:00Z"},
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "out.json")
	if err := SaveResults(results, path, "json"); err != nil {
		t.Fatalf("save json failed: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got []TestResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("expected 1 result, got %d", len(got))
	}
	if !strings.Contains(string(data), "select") {
		t.Errorf("expected 'select' in JSON output, got %s", string(data))
	}
}

// TestSaveResults_UnsupportedFormat 验证未知格式返回错误
func TestSaveResults_UnsupportedFormat(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.xml")
	if err := SaveResults(nil, path, "xml"); err == nil {
		t.Fatal("expected error for unsupported format")
	}
}
