package output

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/uncharted-bread/task-3/internal/currency"
)

const (
	dirPermissions  = 0o755
	filePermissions = 0o600
)

type Currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

func FromValutes(valutes []currency.Valute) []Currency {
	result := make([]Currency, 0, len(valutes))

	for _, valute := range valutes {
		result = append(result, Currency{
			NumCode:  valute.NumCode,
			CharCode: valute.CharCode,
			Value:    float64(valute.Value),
		})
	}

	return result
}

func Save(path string, currencies []Currency) error {
	data, err := json.MarshalIndent(currencies, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), dirPermissions); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	if err := os.WriteFile(path, data, filePermissions); err != nil {
		return fmt.Errorf("write output file: %w", err)
	}

	return nil
}
