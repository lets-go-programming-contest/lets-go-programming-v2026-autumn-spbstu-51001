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

var (
	errUnsupportedCharset = errors.New("unsupported charset")
	errEmptyValue         = errors.New("empty Value")
)

// ValCurs описывает корневой элемент XML с курсами валют.
type ValCurs struct {
	Valutes []Valute `xml:"Valute"`
}

// Valute описывает одну валюту в том виде, в каком она приходит из XML.
type Valute struct {
	NumCode  string `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Value    string `xml:"Value"`
}

// Currency описывает валюту в том виде, в каком она попадает в JSON.
type Currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

// Load читает XML и возвращает сырые данные, не меняя их порядок.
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

// SortAndConvert парсит значения и сортирует валюты по убыванию курса.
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

	numCode, err := parseNumCode(numCodeText)
	if err != nil {
		panic(fmt.Errorf("currency %q: %w", charCode, err))
	}

	value, err := parseValue(valueText)
	if err != nil {
		panic(fmt.Errorf("currency %q: %w", charCode, err))
	}

	return Currency{
		NumCode:  numCode,
		CharCode: charCode,
		Value:    value,
	}
}

// parseNumCode превращает NumCode в число. Пустой NumCode допустим: в старых
// выгрузках ЦБ у части записей он отсутствует, но сама запись полезна.
func parseNumCode(text string) (int, error) {
	if text == "" {
		return 0, nil
	}

	parsed, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("parse NumCode %q: %w", text, err)
	}

	return parsed, nil
}

// parseValue превращает Value в число. Пустое значение считается ошибкой,
// иначе курс-заглушку 0 невозможно отличить от настоящего нулевого курса.
func parseValue(text string) (float64, error) {
	if text == "" {
		return 0, errEmptyValue
	}

	normalized := strings.Replace(text, ",", ".", 1)

	parsed, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return 0, fmt.Errorf("parse Value %q: %w", text, err)
	}

	return parsed, nil
}

func charsetReader(charset string, input io.Reader) (io.Reader, error) {
	switch strings.ToLower(strings.TrimSpace(charset)) {
	case "windows-1251", "cp1251":
		return transform.NewReader(input, charmap.Windows1251.NewDecoder()), nil
	default:
		return nil, fmt.Errorf("%w: %q", errUnsupportedCharset, charset)
	}
}
