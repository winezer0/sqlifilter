package httpx

import (
	"net/url"
	"strconv"
	"strings"
)

// 占位符常量
// 标准占位符为 $KEYWORD$ 与 $KEYLENGTH$
const (
	KeywordVar = "$KEYWORD$"
	KeyLenVar  = "$KEYLENGTH$"
)

// ReplacePlaceholders 替换请求模板中的占位符，返回新内容。
// 占位符：
//   - $KEYWORD$    : URL 编码后的关键字
//   - $KEYLENGTH$  : 关键字字节长度
func ReplacePlaceholders(reqContent, keyword string) string {
	encoded := url.QueryEscape(keyword)
	length := strconv.Itoa(len(keyword))
	replaced := strings.ReplaceAll(reqContent, KeywordVar, encoded)
	replaced = strings.ReplaceAll(replaced, KeyLenVar, length)
	return replaced
}
