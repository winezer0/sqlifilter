// Package report 提供测试结果保存功能（CSV/JSON）。
package report

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

// TestResult 表示单条关键字的测试结果
type TestResult struct {
	Keyword    string  `json:"keyword"`
	KeyLength  int     `json:"key_length"`
	Result     bool    `json:"result"`
	Filtered   bool    `json:"filtered"`
	RespTime   float64 `json:"resp_time"`
	RespLength int     `json:"resp_length"`
	Timestamp  string  `json:"timestamp"`
}

// SaveResults 根据 format 保存测试结果到 filename
func SaveResults(results []TestResult, filename, format string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create %s: %w", filename, err)
	}
	defer file.Close()

	switch format {
	case "csv":
		return writeCSV(results, file)
	case "json":
		return writeJSON(results, file)
	default:
		return fmt.Errorf("unsupported format: %s", format)
	}
}

// writeCSV 将结果写入 CSV 文件
func writeCSV(results []TestResult, file *os.File) error {
	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{
		"keyword", "key_length", "result", "filtered",
		"resp_time", "resp_length", "timestamp",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}

	for _, r := range results {
		record := []string{
			r.Keyword,
			strconv.Itoa(r.KeyLength),
			strconv.FormatBool(r.Result),
			strconv.FormatBool(r.Filtered),
			strconv.FormatFloat(r.RespTime, 'f', 4, 64),
			strconv.Itoa(r.RespLength),
			r.Timestamp,
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write record: %w", err)
		}
	}
	return nil
}

// writeJSON 将结果写入 JSON 文件
func writeJSON(results []TestResult, file *os.File) error {
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(results); err != nil {
		return fmt.Errorf("failed to encode JSON: %w", err)
	}
	return nil
}
