package expr

import "testing"

// TestPreprocessExpr_ContainsBare 验证 contains 后无引号标识符自动加引号
func TestPreprocessExpr_ContainsBare(t *testing.T) {
	input := `resp_text contains success`
	want := `resp_text contains "success"`
	got := preprocessExpr(input)
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestPreprocessExpr_ContainsQuoted 验证已有引号的不重复添加
func TestPreprocessExpr_ContainsQuoted(t *testing.T) {
	input := `resp_text contains "success"`
	want := `resp_text contains "success"`
	got := preprocessExpr(input)
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestPreprocessExpr_ContainsKnownVar 验证已知变量名不加引号
func TestPreprocessExpr_ContainsKnownVar(t *testing.T) {
	input := `resp_text contains keyword`
	want := `resp_text contains keyword`
	got := preprocessExpr(input)
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestPreprocessExpr_ContainsWithAnd 验证复合表达式中 contains 处理
func TestPreprocessExpr_ContainsWithAnd(t *testing.T) {
	input := `resp_text contains success and resp_time < 5.0`
	want := `resp_text contains "success" and resp_time < 5.0`
	got := preprocessExpr(input)
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestPreprocessExpr_InArrayBare 验证 in [...] 中无引号标识符自动加引号
func TestPreprocessExpr_InArrayBare(t *testing.T) {
	input := `keyword in [select,union,from]`
	want := `keyword in ["select", "union", "from"]`
	got := preprocessExpr(input)
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestPreprocessExpr_InArrayQuoted 验证 in [...] 中已有引号的不重复添加
func TestPreprocessExpr_InArrayQuoted(t *testing.T) {
	input := `keyword in ["select","from"]`
	want := `keyword in ["select", "from"]`
	got := preprocessExpr(input)
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestPreprocessExpr_InArrayMixed 验证 in [...] 中混合引号的处理
func TestPreprocessExpr_InArrayMixed(t *testing.T) {
	input := `keyword in ["select", union, from]`
	want := `keyword in ["select", "union", "from"]`
	got := preprocessExpr(input)
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestPreprocessExpr_InArrayNumbers 验证 in [...] 中数字不加引号
func TestPreprocessExpr_InArrayNumbers(t *testing.T) {
	input := `keylength in [1, 2, 3]`
	want := `keylength in [1, 2, 3]`
	got := preprocessExpr(input)
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestPreprocessExpr_InArrayKnownVar 验证 in [...] 中已知变量不加引号
func TestPreprocessExpr_InArrayKnownVar(t *testing.T) {
	input := `keyword in [keyword, resp_text]`
	want := `keyword in [keyword, resp_text]`
	got := preprocessExpr(input)
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestPreprocessExpr_InArrayMultiWord 验证 in [...] 中多词项（如 order by）的处理
func TestPreprocessExpr_InArrayMultiWord(t *testing.T) {
	input := `keyword in [order by, group by]`
	want := `keyword in ["order by", "group by"]`
	got := preprocessExpr(input)
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestPreprocessExpr_NoChange 验证不含 contains/in 的表达式不变
func TestPreprocessExpr_NoChange(t *testing.T) {
	input := `resp_time > 3.0`
	want := `resp_time > 3.0`
	got := preprocessExpr(input)
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestPreprocessExpr_Complex 验证复合表达式的完整处理
func TestPreprocessExpr_Complex(t *testing.T) {
	input := `resp_text contains success and keyword in [select,union]`
	want := `resp_text contains "success" and keyword in ["select", "union"]`
	got := preprocessExpr(input)
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestPreprocessExpr_NotContains 验证 not contains 场景
func TestPreprocessExpr_NotContains(t *testing.T) {
	input := `not resp_text contains error`
	want := `not resp_text contains "error"`
	got := preprocessExpr(input)
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestPreprocessExpr_InArraySingleItem 验证 in [...] 单元素数组
func TestPreprocessExpr_InArraySingleItem(t *testing.T) {
	input := `keyword in [select]`
	want := `keyword in ["select"]`
	got := preprocessExpr(input)
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}
