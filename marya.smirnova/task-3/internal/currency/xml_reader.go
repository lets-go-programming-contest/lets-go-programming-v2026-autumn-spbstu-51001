package currency

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

var errUnsupportedEncoding = errors.New("unsupported XML encoding")
var ErrEmptyValue = errors.New("empty rate value")

type Rate float64

func (r *Rate) UnmarshalText(text []byte) error {
	trimmed := strings.TrimSpace(string(text))
	if trimmed == "" {
		return ErrEmptyValue
	}

	value, err := strconv.ParseFloat(
		strings.Replace(trimmed, ",", ".", 1), 64,
	)
	if err != nil {
		return fmt.Errorf("invalid rate: %v", err)
	}
	*r = Rate(value)
	return nil
}

type Currency struct {
	NumCode  int    `json:"num_code"`
	CharCode string `json:"char_code"`
	Value    Rate   `json:"value"`
}

type valCurs struct {
	Valutes []valute `xml:"Valute"`
}

type valute struct {
	NumCode  int    `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Value    string `xml:"Value"`
}

func ReadXML(filename string) ([]Currency, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open XML file: %w", err)
	}

	var data valCurs

	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "failed to close XML file: %v\n", closeErr)
		}
	}()

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		if strings.EqualFold(charset, "windows-1251") {
			return transform.NewReader(input, charmap.Windows1251.NewDecoder()), nil
		}

		if strings.EqualFold(charset, "utf-8") || strings.EqualFold(charset, "utf8") {
			return input, nil
		}

		return nil, fmt.Errorf("%w: %s", errUnsupportedEncoding, charset)
	}

	if err := decoder.Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode XML: %w", err)
	}

	currencies := make([]Currency, 0, len(data.Valutes))

	for _, item := range data.Valutes {
		var value Rate

		err := value.UnmarshalText([]byte(item.Value))
		if err != nil {

		}
		if err != nil {
			return nil, fmt.Errorf("invalid value for %s: %w", item.CharCode, err)
		}

		currencies = append(currencies, Currency{
			NumCode:  item.NumCode,
			CharCode: item.CharCode,
			Value:    value,
		})
	}

	return currencies, nil
}

func SortValutesDesc(currencies []Currency) []Currency {
	sorted := slices.Clone(currencies)

	slices.SortFunc(sorted, func(a, b Currency) int {
		switch {
		case a.Value > b.Value:
			return -1
		case a.Value < b.Value:
			return 1
		default:
			return 0
		}
	})

	return sorted
}
