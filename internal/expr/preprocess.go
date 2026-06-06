// Package expr 中的 preprocess 提供表达式预处理功能。
// 为无引号的字符串字面量自动添加双引号，简化表达式书写。
package expr

import (
	"regexp"
	"strconv"
	"strings"
)

// knownVarsMap 是已知的表达式变量名，不需要自动加引号
var knownVarsMap = map[string]bool{
	"keyword":   true,
	"keylength": true,
	"resp_text": true,
	"resp_time": true,
}

// containsBareRe 匹配 contains 后的无引号标识符
var containsBareRe = regexp.MustCompile(`\bcontains\s+([a-zA-Z_][a-zA-Z0-9_]*)`)

// inArrayRe 匹配 in [...] 结构
var inArrayRe = regexp.MustCompile(`\bin\s*\[([^\]]*)\]`)

// preprocessExpr 对表达式进行预处理，为无引号的字符串字面量自动添加双引号。
// 支持：
//   - contains 后的无引号标识符：contains success → contains "success"
//   - in [...] 中的无引号标识符：in [select,union] → in ["select","union"]
//
// 已知变量名（keyword/keylength/resp_text/resp_time）和数字不会被加引号。
func preprocessExpr(exprStr string) string {
	// 1. 处理 contains 后的无引号标识符
	exprStr = containsBareRe.ReplaceAllStringFunc(exprStr, func(match string) string {
		sub := containsBareRe.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		word := sub[1]
		if knownVarsMap[word] {
			return match
		}
		return `contains "` + word + `"`
	})

	// 2. 处理 in [...] 中的无引号标识符
	exprStr = inArrayRe.ReplaceAllStringFunc(exprStr, func(match string) string {
		sub := inArrayRe.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		content := sub[1]
		items := strings.Split(content, ",")
		for i, item := range items {
			trimmed := strings.TrimSpace(item)
			if trimmed == "" {
				continue
			}
			// 统一规范化为 trim 后的版本
			items[i] = trimmed
			// 已经有引号，不加
			if strings.HasPrefix(trimmed, `"`) {
				continue
			}
			// 数字字面量，不加
			if _, err := strconv.ParseFloat(trimmed, 64); err == nil {
				continue
			}
			// 已知变量，不加
			if knownVarsMap[trimmed] {
				continue
			}
			items[i] = `"` + trimmed + `"`
		}
		return `in [` + strings.Join(items, ", ") + `]`
	})

	return exprStr
}
