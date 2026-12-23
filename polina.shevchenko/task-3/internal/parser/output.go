package parser

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	dirPermissions  = 0o755
	filePermissions = 0o600
)

func SaveJSON(path string, valutes []Valute) {
	err := os.MkdirAll(filepath.Dir(path), dirPermissions)
	if err != nil {
		panic(err)
	}

	data, err := json.MarshalIndent(valutes, "", "    ")
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(path, data, filePermissions)
	if err != nil {
		panic(err)
	}
}
