package rates

import (
	"cmp"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

var errUnsupportedCharset = errors.New("unsupported XML charset")

type xmlCurrency struct {
	NumCode  string `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Nominal  int    `xml:"Nominal"`
	Name     string `xml:"Name"`
	Value    string `xml:"Value"`
}

type xmlRates struct {
	XMLName xml.Name      `xml:"ValCurs"`
	Valutes []xmlCurrency `xml:"Valute"`
}

type Currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

func parseValue(text string) (float64, error) {
	normalized := strings.Replace(strings.TrimSpace(text), ",", ".", 1)

	value, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return 0, fmt.Errorf("parse currency value %q: %w", text, err)
	}

	return value, nil
}

func decodeCurrencies(input io.Reader) ([]Currency, error) {
	decoder := xml.NewDecoder(input)
	decoder.CharsetReader = func(label string, source io.Reader) (io.Reader, error) {
		switch strings.ToLower(label) {
		case "windows-1251":
			return charmap.Windows1251.NewDecoder().Reader(source), nil
		case "utf-8":
			return source, nil
		default:
			return nil, fmt.Errorf("%w: %s", errUnsupportedCharset, label)
		}
	}

	var rates xmlRates
	if err := decoder.Decode(&rates); err != nil {
		return nil, fmt.Errorf("decode currencies: %w", err)
	}

	result := make([]Currency, 0, len(rates.Valutes))

	for index, item := range rates.Valutes {
		numCode := 0

		if text := strings.TrimSpace(item.NumCode); text != "" {
			parsed, err := strconv.Atoi(text)
			if err != nil {
				return nil, fmt.Errorf("currency %d num code: %w", index+1, err)
			}

			numCode = parsed
		}

		value, err := parseValue(item.Value)
		if err != nil {
			return nil, fmt.Errorf("currency %d: %w", index+1, err)
		}

		result = append(result, Currency{
			NumCode:  numCode,
			CharCode: item.CharCode,
			Value:    value,
		})
	}

	return result, nil
}

func SortByValue(values []Currency) {
	slices.SortStableFunc(values, func(left, right Currency) int {
		return cmp.Compare(right.Value, left.Value)
	})
}

func ReadXML(path string) ([]Currency, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open input %q: %w", path, err)
	}

	values, decodeErr := decodeCurrencies(file)
	closeErr := file.Close()

	if decodeErr != nil {
		return nil, decodeErr
	}

	if closeErr != nil {
		return nil, fmt.Errorf("close input %q: %w", path, closeErr)
	}

	return values, nil
}
