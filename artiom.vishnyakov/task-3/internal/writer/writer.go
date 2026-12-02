package writer

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const outputDirPerm os.FileMode = 0o755

// WriteJSON записывает data в path в виде форматированного JSON.
// Ошибки кодирования и закрытия файла объединяются: ни одна из них не теряется
// и повторной паники не возникает.
func WriteJSON(path string, data any) error {
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, outputDirPerm); err != nil {
			return fmt.Errorf("create output directory %q: %w", dir, err)
		}
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create output file %q: %w", path, err)
	}

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	encodeErr := encoder.Encode(data)
	if encodeErr != nil {
		encodeErr = fmt.Errorf("encode JSON: %w", encodeErr)
	}

	closeErr := file.Close()
	if closeErr != nil {
		closeErr = fmt.Errorf("close output file %q: %w", path, closeErr)
	}

	return errors.Join(encodeErr, closeErr)
}
