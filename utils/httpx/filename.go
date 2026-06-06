package httpx

import (
	"fmt"
	"strings"
)

// safeFilenameChars 定义允许保留的字符集，其它字符将被替换为下划线
// 注意：保留点号以兼容 IP/域名
var filenameReplacer = strings.NewReplacer(
	"/", "_",
	"\\", "_",
	"?", "_",
	"#", "_",
	"=", "_",
	"&", "_",
	"+", "_",
	"@", "_",
	":", "_",
	"*", "_",
	"<", "_",
	">", "_",
	"|", "_",
	"\"", "_",
	"'", "_",
	"%20", "_",
	"%27", "_",
	"%22", "_",
	"%3C", "_",
	"%3E", "_",
	"%7E", "_",
)

// SanitizeFilename 将 URL 规范化为安全的文件名片段，不含扩展名。
// 规则：去除协议前缀，将不安全字符替换为下划线，合并连续下划线，
// 限制最大长度为 100 字符。
func SanitizeFilename(name string) string {
	name = strings.TrimPrefix(name, "http://")
	name = strings.TrimPrefix(name, "https://")
	name = filenameReplacer.Replace(name)

	// 合并连续下划线
	for strings.Contains(name, "__") {
		name = strings.ReplaceAll(name, "__", "_")
	}

	// 限制长度，Windows 路径最长 260，文件名保留安全余度
	if len(name) > 100 {
		name = name[:100]
	}

	// 去除首尾下划线
	name = strings.Trim(name, "_")
	if name == "" {
		name = "sql_check_result"
	}
	return name
}

// BuildOutputFilename 根据请求内容生成输出文件名。
// 格式：<scheme>_<host>_<path>，例如 http_127.0.0.1_5000_filtered_bool
func BuildOutputFilename(reqContent string, ssl bool) string {
	parsed, err := ParseRequest(reqContent, ssl)
	if err != nil {
		return "sql_check_result"
	}
	urlStr := fmt.Sprintf("%s_%s_%s", parsed.Scheme, parsed.Host, parsed.Path)
	return SanitizeFilename(urlStr)
}
