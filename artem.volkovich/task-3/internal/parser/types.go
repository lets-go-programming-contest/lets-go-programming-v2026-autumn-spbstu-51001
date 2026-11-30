package parser

import (
	"fmt"
	"strconv"
	"strings"
)


type Config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

type Value float64;

type Valute struct {
	NumCode   int    `xml:"NumCode"`
	CharCode  string `xml:"CharCode"`
	Nominal   string `xml:"Nominal"`
	Name      string `xml:"Name"`
	Value     Value `xml:"Value"`
	VunitRate string `xml:"VunitRate"`
}

func (v *Value) UnmarshalText(text []byte) error {
    s := strings.ReplaceAll(strings.TrimSpace(string(text)), ",", ".")

    res, err := strconv.ParseFloat(s, 64)
    if err != nil {
        return fmt.Errorf("parse value %q: %w", text, err)
    }

    *v = Value(res)

    return nil
}

type ValCurs struct {
	Date    string   `xml:"Date,attr"`
	Valutes []Valute `xml:"Valute"`
}

type ValJSON struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}
