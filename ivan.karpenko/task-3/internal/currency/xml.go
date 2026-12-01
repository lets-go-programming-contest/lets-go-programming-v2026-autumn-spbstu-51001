package currency

import (
	"bytes"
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

var errUnsupportedCharset = errors.New("unsupported charset")

type commaFloat float64

type Valute struct {
	NumCode  int        `xml:"NumCode"`
	CharCode string     `xml:"CharCode"`
	Value    commaFloat `xml:"Value"`
}

type valCursXML struct {
	XMLName xml.Name `xml:"ValCurs"`
	Date    string   `xml:"Date,attr"`
	Valutes []Valute `xml:"Valute"`
}

func (f *commaFloat) UnmarshalText(b []byte) error {
	s := strings.Replace(strings.TrimSpace(string(b)), ",", ".", 1)

	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Errorf("parse value %q: %w", b, err)
	}

	*f = commaFloat(v)

	return nil
}

func ReadXML(path string) []Valute {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Errorf("read input %q: %w", path, err))
	}

	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.CharsetReader = func(label string, input io.Reader) (io.Reader, error) {
		if strings.EqualFold(label, "windows-1251") {
			return charmap.Windows1251.NewDecoder().Reader(input), nil
		}

		return nil, fmt.Errorf("%w: %q", errUnsupportedCharset, label)
	}

	var valCurs valCursXML
	if err := dec.Decode(&valCurs); err != nil {
		panic(fmt.Errorf("decode xml %q: %w", path, err))
	}

	if len(valCurs.Valutes) == 0 {
		panic("xml: no <Valute> elements")
	}

	return valCurs.Valutes
}

func SortByValueDesc(vs []Valute) {
	slices.SortFunc(vs, func(a, b Valute) int {
		return cmp.Compare(b.Value, a.Value)
	})
}
