// Package httpx provides HTTP request parsing and sending utilities.
package httpx

import (
	"fmt"
	"strings"
)

// ParsedRequest holds the parsed components of a raw HTTP request text.
type ParsedRequest struct {
	Method string
	Scheme string
	Host   string
	Path   string
	Body   string
}

// ParseRequestURL extracts method, host, path and body from a raw HTTP request
// text. The scheme is determined by the provided flag (true for HTTPS).
func ParseRequestURL(reqContent string, ssl bool) (method, host, path, body string, err error) {
	parsed, err := ParseRequest(reqContent, ssl)
	if err != nil {
		return "", "", "", "", err
	}
	return parsed.Method, parsed.Host, parsed.Path, parsed.Body, nil
}

// ParseRequest parses a raw HTTP request into structured fields.
func ParseRequest(reqContent string, ssl bool) (*ParsedRequest, error) {
	lines := strings.Split(reqContent, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
		return nil, fmt.Errorf("request is empty")
	}

	// 解析请求行，例如 "GET /path?a=1 HTTP/1.1"
	reqLine := strings.TrimSpace(lines[0])
	reqParts := strings.Split(reqLine, " ")
	if len(reqParts) < 2 {
		return nil, fmt.Errorf("invalid request line: %s", reqLine)
	}

	// 解析 Host 头
	host, ok := extractHost(lines)
	if !ok {
		return nil, fmt.Errorf("host header not found")
	}

	// 解析 Body
	body := extractBody(lines)

	scheme := "http"
	if ssl {
		scheme = "https"
	}

	return &ParsedRequest{
		Method: reqParts[0],
		Scheme: scheme,
		Host:   host,
		Path:   reqParts[1],
		Body:   body,
	}, nil
}

// extractHost 解析 Host 头部，大小写不敏感
func extractHost(lines []string) (string, bool) {
	for _, line := range lines {
		line = strings.TrimSpace(line)
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "host:") {
			value := strings.TrimSpace(line[len("host:"):])
			return value, value != ""
		}
	}
	return "", false
}

// extractBody 解析 Body（首个空行之后的所有内容）
func extractBody(lines []string) string {
	var body strings.Builder
	bodyStart := false
	for _, line := range lines {
		if bodyStart {
			body.WriteString(line)
			body.WriteString("\n")
			continue
		}
		if strings.TrimSpace(line) == "" {
			bodyStart = true
		}
	}
	return body.String()
}

// EncodePath 替换 URL 路径中的空格为 %20
func EncodePath(path string) string {
	return strings.ReplaceAll(path, " ", "%20")
}
