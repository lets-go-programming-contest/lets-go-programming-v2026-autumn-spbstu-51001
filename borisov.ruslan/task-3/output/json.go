package output

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const (
	directoryPermissions = 0o750
	filePermissions      = 0o600
)

func SaveJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("encode JSON: %w", err)
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, directoryPermissions); err != nil {
		return fmt.Errorf("create directory %q: %w", dir, err)
	}

	if err := os.WriteFile(path, data, filePermissions); err != nil {
		return fmt.Errorf("write JSON %q: %w", path, err)
	}

	return nil
}
