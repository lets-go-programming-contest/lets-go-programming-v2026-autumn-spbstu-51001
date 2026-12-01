package output

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/restorte/task-3/internal/currency"
)

const (
	dirPerm  os.FileMode = 0o755
	filePerm os.FileMode = 0o644
)

type currencyOut struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

func WriteJSON(path string, vs []currency.Valute) {
	out := make([]currencyOut, 0, len(vs))
	for _, v := range vs {
		out = append(out, currencyOut{
			NumCode:  v.NumCode,
			CharCode: v.CharCode,
			Value:    float64(v.Value),
		})
	}

	data, err := json.MarshalIndent(out, "", "    ")
	if err != nil {
		panic(fmt.Errorf("encode json: %w", err))
	}

	if err := os.MkdirAll(filepath.Dir(path), dirPerm); err != nil {
		panic(fmt.Errorf("create dir for %q: %w", path, err))
	}

	if err := os.WriteFile(path, data, filePerm); err != nil {
		panic(fmt.Errorf("write output %q: %w", path, err))
	}
}
