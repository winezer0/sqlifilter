// Package fileio 提供通用文件读写工具。
package fileio

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const (
	// DefaultBufferSize 是 Scanner 初始缓冲大小
	DefaultBufferSize = 64 * 1024
	// MaxBufferSize 是 Scanner 最大缓冲大小（16MB），足以容纳常规 HTTP 请求
	MaxBufferSize = 16 * 1024 * 1024
)

// ReadFile 读取文件全部内容。提升 bufio.Scanner 默认缓冲，
// 避免大文件触发 bufio.ErrTooLong。
func ReadFile(filename string) (string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return "", fmt.Errorf("failed to open %s: %w", filename, err)
	}
	defer file.Close()

	var content strings.Builder
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, DefaultBufferSize), MaxBufferSize)
	for scanner.Scan() {
		content.WriteString(scanner.Text())
		content.WriteString("\n")
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("failed to scan %s: %w", filename, err)
	}
	return content.String(), nil
}
