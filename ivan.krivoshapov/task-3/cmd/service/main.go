package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/ahahhaha67/lets-go-programming-v2026-autumn-spbstu-51001/ivan.krivoshapov/task-3/internal/currency"
	"go.yaml.in/yaml/v3"
)

const dirPermissions = 0o755

var (
	errMultipleConfigDocuments = errors.New("must contain one YAML document")
	errMissingConfigPaths      = errors.New("must specify input-file and output-file")
)

type Config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

type ValuteJSON struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

func LoadConfig(path string) Config {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Errorf("read config %q: %w", path, err))
	}

	var config Config

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&config); err != nil {
		panic(fmt.Errorf("decode YAML %q: %w", path, err))
	}

	var extra yaml.Node

	err = decoder.Decode(&extra)
	if err == nil {
		panic(fmt.Errorf("config %q: %w", path, errMultipleConfigDocuments))
	}

	if !errors.Is(err, io.EOF) {
		panic(fmt.Errorf("decode YAML %q: %w", path, err))
	}

	config.InputFile = strings.TrimSpace(config.InputFile)
	config.OutputFile = strings.TrimSpace(config.OutputFile)

	if config.InputFile == "" || config.OutputFile == "" {
		panic(fmt.Errorf("config %q: %w", path, errMissingConfigPaths))
	}

	return config
}

func toValutesJSON(valutes []currency.Valute) []ValuteJSON {
	result := make([]ValuteJSON, 0, len(valutes))

	for _, valute := range valutes {
		// A missing numerical code is represented as 0 in JSON.
		numCode := 0

		if code := strings.TrimSpace(valute.NumCode); code != "" {
			parsedCode, err := strconv.Atoi(code)
			if err != nil {
				panic(fmt.Errorf("invalid NumCode for currency %q: %w", valute.ID, err))
			}

			numCode = parsedCode
		}

		result = append(result, ValuteJSON{
			NumCode:  numCode,
			CharCode: strings.TrimSpace(valute.CharCode),
			Value:    valute.Value.Float64(),
		})
	}

	return result
}

func sortValutesByValueDesc(valutes []ValuteJSON) {
	sort.SliceStable(valutes, func(i, j int) bool {
		return valutes[i].Value > valutes[j].Value
	})
}

func SaveValutesJSON(valutes []ValuteJSON, path string) {
	data, err := json.MarshalIndent(valutes, "", "  ")
	if err != nil {
		panic(fmt.Errorf("encode JSON: %w", err))
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, dirPermissions); err != nil {
		panic(fmt.Errorf("create output directory %q: %w", dir, err))
	}

	// Write in the destination directory so renaming replaces the file atomically.
	file, err := os.CreateTemp(dir, ".valutes-*.json")
	if err != nil {
		panic(fmt.Errorf("create output file for %q: %w", path, err))
	}

	tempPath := file.Name()

	defer func() {
		if err := os.Remove(tempPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("remove temporary JSON %q: %v", tempPath, err)
		}
	}()

	_, writeErr := file.Write(data)
	closeErr := file.Close()

	if writeErr != nil {
		panic(fmt.Errorf("write JSON %q: %w", path, writeErr))
	}

	if closeErr != nil {
		panic(fmt.Errorf("close JSON %q: %w", path, closeErr))
	}

	if err := os.Rename(tempPath, path); err != nil {
		panic(fmt.Errorf("save JSON %q: %w", path, err))
	}
}

func main() {
	configPath := flag.String("config", "config.yaml", "path to the config file")
	flag.Parse()

	if *configPath == "" {
		panic("config path is empty")
	}

	config := LoadConfig(*configPath)

	valCurs, err := currency.LoadValCurs(config.InputFile)
	if err != nil {
		panic(err)
	}

	valutes := toValutesJSON(valCurs.Valutes)
	sortValutesByValueDesc(valutes)
	SaveValutesJSON(valutes, config.OutputFile)
}
