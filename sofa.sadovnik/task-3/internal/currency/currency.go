package currency

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

var (
	errTrailing = errors.New("unexpected content after ValCurs")
	errEncoding = errors.New("unsupported XML encoding")
	errValue    = errors.New("expected a finite currency value")
)

type Amount float64

func (a *Amount) UnmarshalText(text []byte) error {
	number := strings.Replace(strings.TrimSpace(string(text)), ",", ".", 1)

	value, err := strconv.ParseFloat(number, 64)
	if err != nil {
		return fmt.Errorf("invalid Value %q: %w", text, err)
	}

	if math.IsNaN(value) || math.IsInf(value, 0) {
		return errValue
	}

	*a = Amount(value)

	return nil
}

type Rate struct {
	Number int     `json:"num_code"  xml:"NumCode"`
	Code   string  `json:"char_code" xml:"CharCode"`
	Value  *Amount `json:"value"     xml:"Value"`
}

func charsetReader(label string, input io.Reader) (io.Reader, error) {
	if strings.EqualFold(label, "windows-1251") {
		return charmap.Windows1251.NewDecoder().Reader(input), nil
	}

	return nil, fmt.Errorf("%w: %s", errEncoding, label)
}

func checkTrailer(decoder *xml.Decoder) error {
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("read end of XML: %w", err)
		}

		switch data := token.(type) {
		case xml.Comment, xml.ProcInst:
		case xml.CharData:
			if len(bytes.TrimSpace(data)) != 0 {
				return errTrailing
			}
		default:
			return errTrailing
		}
	}
}

func Read(filename string) ([]Rate, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("open rates: %w", err)
	}

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = charsetReader

	var document struct {
		XMLName xml.Name `xml:"ValCurs"`
		Rates   []Rate   `xml:"Valute"`
	}

	document.Rates = make([]Rate, 0)

	decodeErr := decoder.Decode(&document)
	if decodeErr == nil {
		decodeErr = checkTrailer(decoder)
	}

	closeErr := file.Close()

	if decodeErr != nil {
		return nil, fmt.Errorf("decode %q: %w", filename, decodeErr)
	}

	if closeErr != nil {
		return nil, fmt.Errorf("close XML: %w", closeErr)
	}

	for _, rate := range document.Rates {
		if rate.Value == nil {
			return nil, fmt.Errorf("%s: %w", rate.Code, errValue)
		}
	}

	return document.Rates, nil
}

func Sort(rates []Rate) {
	slices.SortStableFunc(rates, func(first, second Rate) int {
		return cmp.Compare(*second.Value, *first.Value)
	})
}
