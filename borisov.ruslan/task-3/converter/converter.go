package converter

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/RBorisov6/task-3/output"
	"go.yaml.in/yaml/v3"
	"golang.org/x/net/html/charset"
)

var (
	errMissingFields = errors.New("required configuration fields are missing")
	errEmptyValue    = errors.New("empty currency Value")
)

type config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

type currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

type RateValue float64

func (v *RateValue) UnmarshalText(text []byte) error {
	rateText := strings.TrimSpace(string(text))
	if rateText == "" {
		return errEmptyValue
	}

	value, err := strconv.ParseFloat(strings.ReplaceAll(rateText, ",", "."), 64)
	if err != nil {
		return fmt.Errorf("parse Value %q: %w", rateText, err)
	}

	*v = RateValue(value)

	return nil
}

type xmlCurrency struct {
	NumCode  string     `xml:"NumCode"`
	CharCode string     `xml:"CharCode"`
	Value    *RateValue `xml:"Value"`
}

type xmlRates struct {
	XMLName    xml.Name      `xml:"ValCurs"`
	Currencies []xmlCurrency `xml:"Valute"`
}

func Run(configPath string) error {
	cfg, err := loadConfig(configPath)
	if err != nil {
		return err
	}

	currencies, err := loadCurrencies(cfg.InputFile)
	if err != nil {
		return err
	}

	sort.Slice(currencies, func(i, j int) bool {
		return currencies[i].Value > currencies[j].Value
	})

	if err := output.SaveJSON(cfg.OutputFile, currencies); err != nil {
		return fmt.Errorf("save currencies to JSON: %w", err)
	}

	return nil
}

func loadConfig(path string) (config, error) {
	var cfg config

	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read config %q: %w", path, err)
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("decode YAML %q: %w", path, err)
	}

	if cfg.InputFile == "" || cfg.OutputFile == "" {
		return cfg, fmt.Errorf("config %q: %w", path, errMissingFields)
	}

	return cfg, nil
}

func loadCurrencies(path string) ([]currency, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open XML %q: %w", path, err)
	}

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = charset.NewReaderLabel

	var rates xmlRates

	decodeErr := decoder.Decode(&rates)
	closeErr := file.Close()

	if decodeErr != nil {
		return nil, fmt.Errorf("decode XML %q: %w", path, decodeErr)
	}

	if closeErr != nil {
		return nil, fmt.Errorf("close XML %q: %w", path, closeErr)
	}

	currencies := make([]currency, 0, len(rates.Currencies))

	for _, item := range rates.Currencies {
		code := 0

		if s := strings.TrimSpace(item.NumCode); s != "" {
			code, err = strconv.Atoi(s)
			if err != nil {
				return nil, fmt.Errorf("parse NumCode %q: %w", s, err)
			}
		}

		if item.Value == nil {
			return nil, fmt.Errorf("currency %q: %w", item.CharCode, errEmptyValue)
		}

		currencies = append(currencies, currency{
			NumCode:  code,
			CharCode: item.CharCode,
			Value:    float64(*item.Value),
		})
	}

	return currencies, nil
}
