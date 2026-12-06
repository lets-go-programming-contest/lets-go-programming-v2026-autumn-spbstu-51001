package currency

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/dassrm/task-3/internal/cbr"
)

const (
	dirPermissions  = 0o750
	filePermissions = 0o600
	jsonIndent      = "  "
)

type Currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

func Convert(valutes []cbr.Valute) []Currency {
	result := make([]Currency, 0, len(valutes))

	for _, item := range valutes {
		result = append(result, Currency{
			NumCode:  item.NumCode,
			CharCode: item.CharCode,
			Value:    float64(item.Value),
		})
	}

	return result
}

func SortByValueDescending(items []Currency) []Currency {
	sorted := slices.Clone(items)

	slices.SortStableFunc(sorted, func(first, second Currency) int {
		return cmp.Compare(second.Value, first.Value)
	})

	return sorted
}

func Save(path string, items []Currency) error {
	err := os.MkdirAll(filepath.Dir(path), dirPermissions)
	if err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	data, err := json.MarshalIndent(items, "", jsonIndent)
	if err != nil {
		return fmt.Errorf("encoding result: %w", err)
	}

	err = os.WriteFile(path, data, filePermissions)
	if err != nil {
		return fmt.Errorf("writing output file: %w", err)
	}

	return nil
}
