package cbr

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

const floatBitSize = 64

var errUnsupportedCharset = errors.New("unsupported xml charset")

type Decimal float64

type Valute struct {
	NumCode  int     `xml:"NumCode"`
	CharCode string  `xml:"CharCode"`
	Value    Decimal `xml:"Value"`
}

type valCurs struct {
	XMLName xml.Name `xml:"ValCurs"`
	Valutes []Valute `xml:"Valute"`
}

func (value *Decimal) UnmarshalText(text []byte) error {
	normalized := strings.Replace(strings.TrimSpace(string(text)), ",", ".", 1)

	parsed, err := strconv.ParseFloat(normalized, floatBitSize)
	if err != nil {
		return fmt.Errorf("parsing value %q: %w", text, err)
	}

	*value = Decimal(parsed)

	return nil
}

func LoadValutes(path string) ([]Valute, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading input file: %w", err)
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = charsetReader

	var rates valCurs

	err = decoder.Decode(&rates)
	if err != nil {
		return nil, fmt.Errorf("decoding input file: %w", err)
	}

	return rates.Valutes, nil
}

func charsetReader(charset string, input io.Reader) (io.Reader, error) {
	if strings.EqualFold(charset, "windows-1251") {
		return charmap.Windows1251.NewDecoder().Reader(input), nil
	}

	return nil, fmt.Errorf("%w: %s", errUnsupportedCharset, charset)
}
