package currency

import (
	"encoding/xml"
	"fmt"
	"os"
)

type ValCurs struct {
	Date    string   `xml:"Date,attr"`
	Valutes []Valute `xml:"Valute"`
}

type Valute struct {
	NumCode  int    `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Nominal  int    `xml:"Nominal"`
	Name     string `xml:"Name"`
	Value    string `xml:"Value"`
}

func Load(path string) (ValCurs, error) {
	file, err := os.Open(path)
	if err != nil {
		return ValCurs{}, fmt.Errorf("open input file: %w", err)
	}
	defer file.Close()

	var valCurs ValCurs

	decoder := xml.NewDecoder(file)
	if err := decoder.Decode(&valCurs); err != nil {
		return ValCurs{}, fmt.Errorf("decode xml: %w", err)
	}

	return valCurs, nil
}
