// Package dataset 提供 SQL 关键字数据集的加载能力。
package dataset

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"sqlifilter/embeds"
)

// DBKey 表示一条 SQL 关键字记录
type DBKey struct {
	Keyword string
	Remark  string
}

// Loader 用于按线性策略加载关键字：file -> embed -> dbkeys/<type>.csv
type Loader struct {
	// DBKeysDir 默认的 dbkeys 目录，可由外部覆盖
	DBKeysDir string
}

// NewLoader 构造一个 Loader，若 dbKeysDir 为空则使用可执行文件所在目录的 dbkeys 子目录
func NewLoader(dbKeysDir string) *Loader {
	if dbKeysDir == "" {
		dbKeysDir = filepath.Join(filepath.Dir(os.Args[0]), "dbkeys")
	}
	return &Loader{DBKeysDir: dbKeysDir}
}

// Load 按 file -> embed -> dbkeys/<type> 的线性策略加载关键字。
// 如果 source 是已存在的文件路径，优先读取文件；否则视为数据库类型
// （如 mysql、mssql）依次尝试 embed 和 dbkeys 目录。
func (l *Loader) Load(source string) ([]DBKey, error) {
	if _, err := os.Stat(source); err == nil {
		return readFromFile(source)
	}
	return l.loadByType(source)
}

// loadByType 按 embed -> dbkeys 目录的顺序加载指定数据库类型的关键字
func (l *Loader) loadByType(dbType string) ([]DBKey, error) {
	if content, err := embeds.GetEmbeddedDBKeys(dbType); err == nil {
		return parseCSV(strings.NewReader(string(content)))
	}

	dbkeysPath := filepath.Join(l.DBKeysDir, fmt.Sprintf("dbkeys_%s.csv", dbType))
	if _, err := os.Stat(dbkeysPath); err == nil {
		return readFromFile(dbkeysPath)
	}

	return nil, fmt.Errorf("keywords source not found: %s (tried file, embedded, dbkeys dir)", dbType)
}

// readFromFile 从文件路径读取 CSV
func readFromFile(path string) ([]DBKey, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open %s: %w", path, err)
	}
	defer file.Close()
	return parseCSV(file)
}

// parseCSV 解析 CSV 内容，跳过首行表头
func parseCSV(r io.Reader) ([]DBKey, error) {
	reader := csv.NewReader(r)
	if _, err := reader.Read(); err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	var keys []DBKey
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read record: %w", err)
		}
		if len(record) >= 2 {
			keys = append(keys, DBKey{Keyword: record[0], Remark: record[1]})
		}
	}
	return keys, nil
}
