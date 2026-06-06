// Package expr 提供表达式解析与校验能力，封装 github.com/antonmedv/expr。
//
// expr 内置支持的语法：
//   - 变量：keyword / keylength / resp_text / resp_time
//   - 操作符：+ - * / % ** == != < > <= >= and or not in contains
//   - 字符串 contains 子串： resp_text contains "success"
//   - 元素 in 数组：          keyword in ["select", "from"]
//
// 此外注册了 length/counts 辅助函数。
package expr

import (
	"fmt"
	"strings"

	"github.com/antonmedv/expr"
	"github.com/antonmedv/expr/vm"
)

// 可用变量名列表
var defaultVars = []string{"keyword", "keylength", "resp_text", "resp_time"}

// lengthExprFn 返回字符串长度（expr 不内置 length 函数）
func lengthExprFn(params ...any) (any, error) {
	if len(params) != 1 {
		return nil, fmt.Errorf("length expects 1 arg, got %d", len(params))
	}
	s, ok := params[0].(string)
	if !ok {
		return nil, fmt.Errorf("length expects string")
	}
	return len(s), nil
}

// countsExprFn 返回 substr 在 text 中出现的次数
func countsExprFn(params ...any) (any, error) {
	if len(params) != 2 {
		return nil, fmt.Errorf("counts expects 2 args, got %d", len(params))
	}
	text, ok1 := params[0].(string)
	substr, ok2 := params[1].(string)
	if !ok1 || !ok2 {
		return nil, fmt.Errorf("counts expects (string, string)")
	}
	return strings.Count(text, substr), nil
}

// compileOptions 返回表达式编译选项，包含变量类型与函数注册。
// contains / in 是 expr 内置操作符，无需手动注册。
func compileOptions(vars map[string]interface{}) []expr.Option {
	env := make(map[string]interface{}, len(vars))
	for k, v := range vars {
		env[k] = v
	}
	return []expr.Option{
		expr.Env(env),
		expr.AllowUndefinedVariables(),
		expr.Function("length", lengthExprFn, new(func(string) int)),
		expr.Function("counts", countsExprFn, new(func(string, string) int)),
	}
}

// ValidateExpression 校验 exprStr 能否被正确编译。
// vars 用于提供类型推断的样例变量。
// 会先对表达式进行预处理（无引号字符串自动加引号）。
func ValidateExpression(exprStr string, vars map[string]interface{}) error {
	exprStr = preprocessExpr(exprStr)
	opts := compileOptions(vars)
	if _, err := expr.Compile(exprStr, opts...); err != nil {
		return fmt.Errorf("invalid expression %q: %w", exprStr, err)
	}
	return nil
}

// Evaluate 编译并运行表达式，返回运行结果。
// 会先对表达式进行预处理（无引号字符串自动加引号）。
func Evaluate(exprStr string, vars map[string]interface{}) (interface{}, error) {
	exprStr = preprocessExpr(exprStr)
	opts := compileOptions(vars)
	program, err := expr.Compile(exprStr, opts...)
	if err != nil {
		return nil, fmt.Errorf("compile expression failed: %w", err)
	}
	output, err := vm.Run(program, vars)
	if err != nil {
		return nil, fmt.Errorf("run expression failed: %w", err)
	}
	return output, nil
}

// DefaultVars 返回用于启动期校验的样例变量。
func DefaultVars() map[string]interface{} {
	return map[string]interface{}{
		"keyword":   "test",
		"keylength": 4,
		"resp_text": "test response",
		"resp_time": 1.0,
	}
}

// VariableNames 返回当前可用的变量名列表
func VariableNames() []string {
	out := make([]string, len(defaultVars))
	copy(out, defaultVars)
	return out
}
