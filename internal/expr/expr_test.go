package expr

import (
	"strings"
	"testing"
)

// TestValidateExpression_Contains 验证 contains 操作符语法校验通过
// expr 内置 contains 操作符，支持 "string contains substring" 语法
func TestValidateExpression_Contains(t *testing.T) {
	vars := DefaultVars()
	if err := ValidateExpression(`resp_text contains "success"`, vars); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

// TestValidateExpression_In 验证 in 操作符语法校验通过
// expr 内置 in 操作符，支持 "value in [array]" 语法
func TestValidateExpression_In(t *testing.T) {
	vars := DefaultVars()
	if err := ValidateExpression(`keyword in ["select", "from"]`, vars); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

// TestValidateExpression_Length 验证 length 函数
func TestValidateExpression_Length(t *testing.T) {
	vars := DefaultVars()
	if err := ValidateExpression(`length(resp_text) > 0`, vars); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

// TestValidateExpression_Counts 验证 counts 函数
func TestValidateExpression_Counts(t *testing.T) {
	vars := DefaultVars()
	if err := ValidateExpression(`counts(resp_text, "test") > 0`, vars); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

// TestValidateExpression_Complex 验证复杂表达式
func TestValidateExpression_Complex(t *testing.T) {
	vars := DefaultVars()
	exprStr := `resp_text contains "success" and resp_time < 2.0`
	if err := ValidateExpression(exprStr, vars); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

// TestValidateExpression_Invalid 校验错误表达式应返回错误
func TestValidateExpression_Invalid(t *testing.T) {
	vars := DefaultVars()
	err := ValidateExpression(`@@@invalid`, vars)
	if err == nil {
		t.Fatal("expected error for malformed expression")
	}
}

// TestEvaluate_Contains 验证 contains 实际求值
func TestEvaluate_Contains(t *testing.T) {
	vars := map[string]interface{}{
		"keyword":   "select",
		"keylength": 6,
		"resp_text": "the operation was a success",
		"resp_time": 0.1,
	}
	got, err := Evaluate(`resp_text contains "success"`, vars)
	if err != nil {
		t.Fatalf("evaluate failed: %v", err)
	}
	if got != true {
		t.Fatalf("expected true, got %v", got)
	}
}

// TestEvaluate_In 验证 in 实际求值
func TestEvaluate_In(t *testing.T) {
	vars := map[string]interface{}{
		"keyword":   "select",
		"keylength": 6,
		"resp_text": "",
		"resp_time": 0.0,
	}
	got, err := Evaluate(`keyword in ["select", "from"]`, vars)
	if err != nil {
		t.Fatalf("evaluate failed: %v", err)
	}
	if got != true {
		t.Fatalf("expected true, got %v", got)
	}
}

// TestEvaluate_InFalse 验证 in 不存在场景返回 false
func TestEvaluate_InFalse(t *testing.T) {
	vars := map[string]interface{}{
		"keyword":   "or",
		"keylength": 2,
		"resp_text": "",
		"resp_time": 0.0,
	}
	got, err := Evaluate(`keyword in ["select", "from"]`, vars)
	if err != nil {
		t.Fatalf("evaluate failed: %v", err)
	}
	if got != false {
		t.Fatalf("expected false, got %v", got)
	}
}

// TestEvaluate_RespTime 验证 resp_time 数值比较
func TestEvaluate_RespTime(t *testing.T) {
	vars := map[string]interface{}{
		"keyword":   "sleep",
		"keylength": 5,
		"resp_text": "",
		"resp_time": 3.5,
	}
	got, err := Evaluate(`resp_time > 3.0`, vars)
	if err != nil {
		t.Fatalf("evaluate failed: %v", err)
	}
	if got != true {
		t.Fatalf("expected true, got %v", got)
	}
}

// TestEvaluate_Length 验证 length 函数
func TestEvaluate_Length(t *testing.T) {
	vars := map[string]interface{}{
		"keyword":   "select",
		"keylength": 6,
		"resp_text": "hello world",
		"resp_time": 0.0,
	}
	got, err := Evaluate(`length(resp_text)`, vars)
	if err != nil {
		t.Fatalf("evaluate failed: %v", err)
	}
	if got != 11 {
		t.Fatalf("expected 11, got %v", got)
	}
}

// TestDefaultVars_AllKeys 验证默认变量包含所有需要的键
func TestDefaultVars_AllKeys(t *testing.T) {
	vars := DefaultVars()
	for _, k := range []string{"keyword", "keylength", "resp_text", "resp_time"} {
		if _, ok := vars[k]; !ok {
			t.Errorf("default vars missing key %q", k)
		}
	}
}

// TestVariableNames 验证变量名列表非空
func TestVariableNames(t *testing.T) {
	names := VariableNames()
	if len(names) == 0 {
		t.Fatal("expected non-empty variable names")
	}
	if !contains(names, "resp_text") {
		t.Errorf("resp_text should be in variable names, got %v", names)
	}
}

// contains 工具函数
func contains(s []string, target string) bool {
	for _, v := range s {
		if v == target {
			return true
		}
	}
	return false
}

// TestEvaluateCompileError 验证编译失败返回错误
func TestEvaluateCompileError(t *testing.T) {
	_, err := Evaluate(`@@@invalid`, DefaultVars())
	if err == nil {
		t.Fatal("expected compile error")
	}
	if !strings.Contains(err.Error(), "compile") {
		t.Fatalf("expected compile error, got %v", err)
	}
}
