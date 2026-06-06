package embeds

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed dbkeys_*.csv
var dbKeysFS embed.FS

// GetEmbeddedDBKeys reads embedded CSV file content
func GetEmbeddedDBKeys(dbType string) ([]byte, error) {
	filename := fmt.Sprintf("dbkeys_%s.csv", dbType)
	return dbKeysFS.ReadFile(filename)
}

// ListEmbeddedDBKeys lists all embedded database key files
func ListEmbeddedDBKeys() ([]string, error) {
	entries, err := dbKeysFS.ReadDir(".")
	if err != nil {
		return nil, err
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() {
			files = append(files, entry.Name())
		}
	}
	return files, nil
}

// GenerateDBKeysFiles extracts embedded files to target directory
func GenerateDBKeysFiles(targetDir string) error {
	// Create target directory if not exists
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %v", err)
	}

	// List all embedded files
	files, err := ListEmbeddedDBKeys()
	if err != nil {
		return fmt.Errorf("failed to list embedded files: %v", err)
	}

	// Extract each file
	for _, filename := range files {
		content, err := dbKeysFS.ReadFile(filename)
		if err != nil {
			return fmt.Errorf("failed to read embedded file %s: %v", filename, err)
		}

		targetPath := filepath.Join(targetDir, filename)
		if err := os.WriteFile(targetPath, content, 0644); err != nil {
			return fmt.Errorf("failed to write file %s: %v", targetPath, err)
		}
		fmt.Printf("Generated: %s\n", targetPath)
	}

	return nil
}
