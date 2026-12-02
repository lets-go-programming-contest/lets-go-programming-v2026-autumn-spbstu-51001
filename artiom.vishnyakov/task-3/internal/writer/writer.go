package writer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const outputDirPerm os.FileMode = 0o755

func WriteJSON(path string, data any) {
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, outputDirPerm); err != nil {
			panic(fmt.Errorf("create output directory %q: %w", dir, err))
		}
	}

	file, err := os.Create(path)
	if err != nil {
		panic(fmt.Errorf("create output file %q: %w", path, err))
	}

	// Флаг для предотвращения двойной паники
	success := false
	defer func() {
		closeErr := file.Close()
		if !success && closeErr != nil {
			panic(fmt.Errorf("close output file %q: %w", path, closeErr))
		}
	}()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(data); err != nil {
		panic(fmt.Errorf("encode JSON: %w", err)) // Здесь паника, success остается false
	}

	success = true
}
