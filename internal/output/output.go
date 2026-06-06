// Package output 负责测试结果的输出文件路径解析与命名。
package output

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"sqlifilter/utils/report"
)

// Options 输出配置
type Options struct {
	// OutputFile 用户显式指定的输出路径（可选）
	OutputFile string
	// Format 文件格式 csv/json
	Format string
	// ReqContent 原始请求模板（用于生成默认文件名）
	ReqContent string
	// SSL 是否 HTTPS（影响默认文件名）
	SSL bool
	// DefaultName 缺省文件名片段生成器（scheme_host_path）
	DefaultName func(reqContent string, ssl bool) string
	// ResultDir 结果目录，默认为 "result"
	ResultDir string
}

// Resolve 生成最终输出路径。当 OutputFile 为空时使用默认命名规则。
// 同时确保结果目录存在。
func Resolve(opts Options) (string, error) {
	name := opts.OutputFile
	if name == "" {
		base := "sql_check_result"
		if opts.DefaultName != nil {
			base = opts.DefaultName(opts.ReqContent, opts.SSL)
		}
		// 加入时间戳避免覆盖历史结果
		stamp := time.Now().Format("20060102_150405")
		name = fmt.Sprintf("%s_%s.%s", base, stamp, opts.Format)
	}

	dir := filepath.Dir(name)
	if dir == "." || dir == "" {
		resultDir := opts.ResultDir
		if resultDir == "" {
			resultDir = "result"
		}
		name = filepath.Join(resultDir, name)
		dir = resultDir
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create output dir %s: %w", dir, err)
	}
	return name, nil
}

// Save 是 Resolve + report.SaveResults 的快捷封装。
func Save(opts Options, results []report.TestResult) (string, error) {
	path, err := Resolve(opts)
	if err != nil {
		return "", err
	}
	if err := report.SaveResults(results, path, opts.Format); err != nil {
		return "", err
	}
	return path, nil
}
