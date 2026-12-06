package currency

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

var errUnsupportedCharset = errors.New("unsupported charset")

type ValCurs struct {
	Date    string   `xml:"Date,attr"`
	Valutes []Valute `xml:"Valute"`
}

type Valute struct {
	NumCode  int    `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Nominal  int    `xml:"Nominal"`
	Name     string `xml:"Name"`
	Value    Value  `xml:"Value"`
}

func Load(path string) (ValCurs, error) {
	file, err := os.Open(path)
	if err != nil {
		return ValCurs{}, fmt.Errorf("open input file: %w", err)
	}

	defer func() {
		_ = file.Close()
	}()

	var valCurs ValCurs

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		switch strings.ToLower(charset) {
		case "windows-1251":
			return charmap.Windows1251.NewDecoder().Reader(input), nil
		case "utf-8", "":
			return input, nil
		default:
			return nil, fmt.Errorf("%w: %s", errUnsupportedCharset, charset)
		}
	}

	if err := decoder.Decode(&valCurs); err != nil {
		return ValCurs{}, fmt.Errorf("decode xml: %w", err)
	}

	return valCurs, nil
}

func SortByValueDesc(valutes []Valute) []Valute {
	sorted := make([]Valute, len(valutes))
	copy(sorted, valutes)

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Value > sorted[j].Value
	})

	return sorted
}
