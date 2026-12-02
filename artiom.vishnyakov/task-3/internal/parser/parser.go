package parser

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

var errUnsupportedCharset = errors.New("unsupported charset")

type ValCurs struct {
	Valutes []Valute `xml:"Valute"`
}

type Valute struct {
	NumCode  string `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Value    string `xml:"Value"`
}

type Currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

// Load читает XML и возвращает сырые данные.
func Load(path string) ValCurs {
	file, err := os.Open(path)
	if err != nil {
		panic(fmt.Errorf("open XML %q: %w", path, err))
	}
	defer func() { _ = file.Close() }()

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = charsetReader

	var doc ValCurs
	if err := decoder.Decode(&doc); err != nil {
		panic(fmt.Errorf("decode XML %q: %w", path, err))
	}

	return doc
}

// SortAndConvert парсит значения и сортирует по убыванию.
func SortAndConvert(doc ValCurs) []Currency {
	result := make([]Currency, 0, len(doc.Valutes))

	for _, valute := range doc.Valutes {
		result = append(result, parseValute(valute))
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Value > result[j].Value
	})

	return result
}

func parseValute(valute Valute) Currency {
	numCodeText := strings.TrimSpace(valute.NumCode)
	charCode := strings.TrimSpace(valute.CharCode)
	valueText := strings.TrimSpace(valute.Value)

	numCode, _ := strconv.Atoi(numCodeText)

	var value float64
	if valueText != "" {
		normalized := strings.Replace(valueText, ",", ".", 1)
		value, _ = strconv.ParseFloat(normalized, 64)
	}

	return Currency{
		NumCode:  numCode,
		CharCode: charCode,
		Value:    value,
	}
}

func charsetReader(charset string, input io.Reader) (io.Reader, error) {
	switch strings.ToLower(strings.TrimSpace(charset)) {
	case "windows-1251", "cp1251":
		return transform.NewReader(input, charmap.Windows1251.NewDecoder()), nil
	default:
		return nil, fmt.Errorf("%w: %q", errUnsupportedCharset, charset)
	}
}
