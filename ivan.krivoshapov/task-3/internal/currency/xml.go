package currency

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

var (
	errUnsupportedXMLEncoding = errors.New("unsupported XML encoding")
	errTrailingXML            = errors.New("unexpected content after ValCurs")
	errMissingRate            = errors.New("missing Value")
	errNonFiniteRate          = errors.New("exchange rate must be finite")
)

type Valute struct {
	ID       string `xml:"ID,attr"`
	NumCode  string `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Nominal  int    `xml:"Nominal"`
	Name     string `xml:"Name"`
	Value    Rate   `xml:"Value"`
}

type ValCurs struct {
	XMLName xml.Name `xml:"ValCurs"`
	Date    string   `xml:"Date,attr"`
	Valutes []Valute `xml:"Valute"`
}

type Rate struct {
	value   float64
	present bool
}

func (rate *Rate) UnmarshalText(text []byte) error {
	valueText := strings.ReplaceAll(strings.TrimSpace(string(text)), ",", ".")

	value, err := strconv.ParseFloat(valueText, 64)
	if err != nil {
		return fmt.Errorf("invalid Value %q: %w", text, err)
	}

	if math.IsNaN(value) || math.IsInf(value, 0) {
		return fmt.Errorf("invalid Value %q: %w", text, errNonFiniteRate)
	}

	*rate = Rate{value: value, present: true}

	return nil
}

func (rate *Rate) Float64() float64 {
	return rate.value
}

func LoadValCurs(path string) (ValCurs, error) {
	file, err := os.Open(path)
	if err != nil {
		return ValCurs{}, fmt.Errorf("open XML %q: %w", path, err)
	}

	defer func() {
		if err := file.Close(); err != nil {
			log.Printf("close XML %q: %v", path, err)
		}
	}()

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		switch strings.ToLower(charset) {
		case "windows-1251", "cp1251":
			return charmap.Windows1251.NewDecoder().Reader(input), nil
		default:
			return nil, fmt.Errorf("%w %q", errUnsupportedXMLEncoding, charset)
		}
	}

	var valCurs ValCurs

	if err := decoder.Decode(&valCurs); err != nil {
		return ValCurs{}, fmt.Errorf("decode XML %q: %w", path, err)
	}

	if err := checkTrailingXML(decoder); err != nil {
		return ValCurs{}, fmt.Errorf("decode XML %q: %w", path, err)
	}

	for _, valute := range valCurs.Valutes {
		if !valute.Value.present {
			return ValCurs{}, fmt.Errorf("decode XML %q: currency %q: %w", path, valute.ID, errMissingRate)
		}
	}

	return valCurs, nil
}

func checkTrailingXML(decoder *xml.Decoder) error {
	for {
		token, err := decoder.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}

			return fmt.Errorf("read trailing XML: %w", err)
		}

		switch token := token.(type) {
		case xml.Comment, xml.ProcInst:
			continue
		case xml.CharData:
			if strings.TrimSpace(string(token)) == "" {
				continue
			}
		}

		return errTrailingXML
	}
}
