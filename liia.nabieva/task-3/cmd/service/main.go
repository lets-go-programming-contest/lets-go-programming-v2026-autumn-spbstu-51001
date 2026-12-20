package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"flag"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
	"gopkg.in/yaml.v3"
)

type config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

type xmlCurrency struct {
	NumCode  int    `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Value    string `xml:"Value"`
}

type exchangeRates struct {
	XMLName    xml.Name      `xml:"ValCurs"`
	Currencies []xmlCurrency `xml:"Valute"`
}

type currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

func readConfig(path string) config {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	var cfg config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		panic(err)
	}

	cfg.InputFile = strings.TrimSpace(cfg.InputFile)
	cfg.OutputFile = strings.TrimSpace(cfg.OutputFile)

	if cfg.InputFile == "" || cfg.OutputFile == "" {
		panic("input-file and output-file are required")
	}

	return cfg
}

func readCurrencies(path string) []currency {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = charset.NewReaderLabel

	var rates exchangeRates
	if err := decoder.Decode(&rates); err != nil {
		panic(err)
	}

	if len(rates.Currencies) == 0 {
		panic("no currencies found in XML")
	}

	result := make([]currency, 0, len(rates.Currencies))

	for _, item := range rates.Currencies {
		if item.NumCode <= 0 || item.CharCode == "" {
			panic("missing or invalid currency code")
		}

		valueText := strings.ReplaceAll(strings.TrimSpace(item.Value), ",", ".")

		value, err := strconv.ParseFloat(valueText, 64)
		if err != nil {
			panic(err)
		}

		result = append(result, currency{
			NumCode:  item.NumCode,
			CharCode: item.CharCode,
			Value:    value,
		})
	}

	return result
}

func writeJSON(path string, currencies []currency) {
	const (
		dirMode  = 0o755
		fileMode = 0o644
	)

	data, err := json.MarshalIndent(currencies, "", "    ")
	if err != nil {
		panic(err)
	}

	if err := os.MkdirAll(filepath.Dir(path), dirMode); err != nil {
		panic(err)
	}

	if err := os.WriteFile(path, data, fileMode); err != nil {
		panic(err)
	}
}

func main() {
	configPath := flag.String("config", "", "path to YAML config")
	flag.Parse()

	cfg := readConfig(*configPath)
	currencies := readCurrencies(cfg.InputFile)

	sort.SliceStable(currencies, func(i, j int) bool {
		return currencies[i].Value > currencies[j].Value
	})

	writeJSON(cfg.OutputFile, currencies)
}
