package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sonnesso/task-3/internal/currency"
)

const (
	directoryMode = 0o750
	reportMode    = 0o600
)

func Save(path string, rates []currency.Rate) error {
	data, err := json.MarshalIndent(rates, "", "  ")
	if err != nil {
		return fmt.Errorf("encode exchange rates: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), directoryMode); err != nil {
		return fmt.Errorf("prepare report directory: %w", err)
	}

	if err := os.WriteFile(path, data, reportMode); err != nil {
		return fmt.Errorf("write report: %w", err)
	}

	return nil
}
