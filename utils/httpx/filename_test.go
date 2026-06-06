package httpx

import (
	"strings"
	"testing"
)

// TestSanitizeFilename_StripsProtocol 验证去除协议头
func TestSanitizeFilename_StripsProtocol(t *testing.T) {
	got := SanitizeFilename("http://example.com/path")
	if strings.HasPrefix(got, "http") {
		t.Errorf("expected no http prefix, got %q", got)
	}
}

// TestSanitizeFilename_ReplacesUnsafeChars 验证不安全字符被替换
func TestSanitizeFilename_ReplacesUnsafeChars(t *testing.T) {
	got := SanitizeFilename("http://127.0.0.1:5000/api?id=1&name=test")
	for _, bad := range []string{":", "?", "&", "="} {
		if strings.Contains(got, bad) {
			t.Errorf("expected unsafe char %q to be replaced, got %q", bad, got)
		}
	}
}

// TestSanitizeFilename_PreservesDots 验证点号被保留
func TestSanitizeFilename_PreservesDots(t *testing.T) {
	got := SanitizeFilename("http://127.0.0.1/path")
	if !strings.Contains(got, "127.0.0.1") {
		t.Errorf("expected dots preserved, got %q", got)
	}
}

// TestSanitizeFilename_MergesUnderscores 验证合并连续下划线
func TestSanitizeFilename_MergesUnderscores(t *testing.T) {
	got := SanitizeFilename("http://example.com/a//b??c")
	if strings.Contains(got, "__") {
		t.Errorf("expected no consecutive underscores, got %q", got)
	}
}

// TestSanitizeFilename_LengthLimit 验证长度限制
func TestSanitizeFilename_LengthLimit(t *testing.T) {
	long := "http://example.com/" + strings.Repeat("a", 200)
	got := SanitizeFilename(long)
	if len(got) > 100 {
		t.Errorf("expected length <=100, got %d", len(got))
	}
}

// TestBuildOutputFilename 验证 BuildOutputFilename 输出格式
func TestBuildOutputFilename(t *testing.T) {
	got := BuildOutputFilename(sampleRequest, false)
	if !strings.HasPrefix(got, "http_127.0.0.1_5000") {
		t.Errorf("expected scheme_host prefix, got %q", got)
	}
}

// TestBuildOutputFilename_Invalid 验证非法输入返回默认名
func TestBuildOutputFilename_Invalid(t *testing.T) {
	got := BuildOutputFilename("INVALID", false)
	if got != "sql_check_result" {
		t.Errorf("expected default name, got %q", got)
	}
}
