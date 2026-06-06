package httpx

import (
	"strings"
	"testing"
)

// TestReplacePlaceholders_Keyword 验证 $KEYWORD$ 被 URL 编码
// url.QueryEscape 将空格编码为 +（application/x-www-form-urlencoded 风格）
func TestReplacePlaceholders_Keyword(t *testing.T) {
	got := ReplacePlaceholders("id=$KEYWORD$", "select union")
	if !strings.Contains(got, "select+union") {
		t.Errorf("expected URL encoded keyword (space as +), got %q", got)
	}
}

// TestReplacePlaceholders_KeywordSafe 验证不含特殊字符的关键字不变
func TestReplacePlaceholders_KeywordSafe(t *testing.T) {
	got := ReplacePlaceholders("id=$KEYWORD$", "select")
	if !strings.Contains(got, "id=select") {
		t.Errorf("expected unchanged keyword, got %q", got)
	}
}

// TestReplacePlaceholders_KeyLength 验证 $KEYLENGTH$ 被替换
func TestReplacePlaceholders_KeyLength(t *testing.T) {
	got := ReplacePlaceholders("len=$KEYLENGTH$", "select")
	if !strings.Contains(got, "len=6") {
		t.Errorf("expected len=6, got %q", got)
	}
}

// TestReplacePlaceholders_Both 验证多个占位符同时替换
func TestReplacePlaceholders_Both(t *testing.T) {
	tpl := "id=$KEYWORD$&len=$KEYLENGTH$"
	got := ReplacePlaceholders(tpl, "x'y")
	if strings.Contains(got, "$KEYWORD$") || strings.Contains(got, "$KEYLENGTH$") {
		t.Errorf("expected placeholders replaced, got %q", got)
	}
}

// TestReplacePlaceholders_NoPlaceholder 验证无占位符时原样返回
func TestReplacePlaceholders_NoPlaceholder(t *testing.T) {
	tpl := "id=1"
	got := ReplacePlaceholders(tpl, "any")
	if got != tpl {
		t.Errorf("expected unchanged, got %q", got)
	}
}
