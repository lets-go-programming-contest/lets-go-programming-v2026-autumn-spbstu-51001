package output

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/swagainator/task-3/internal/rates"
)

const (
	directoryPermissions = 0o755
	filePermissions      = 0o600
)

func WriteJSON(path string, values []rates.Currency) error {
	data, err := json.MarshalIndent(values, "", "    ")
	if err != nil {
		return fmt.Errorf("encode currencies: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), directoryPermissions); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	if err := os.WriteFile(path, data, filePermissions); err != nil {
		return fmt.Errorf("write output %q: %w", path, err)
	}

	return nil
}
