package parser

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

var ErrEmptyValue = errors.New("empty value")

type Rate float64

func (r *Rate) UnmarshalText(text []byte) error {
	trimmed := strings.TrimSpace(string(text))
	if trimmed == "" {
		return ErrEmptyValue
	}

	number, err := strconv.ParseFloat(strings.Replace(trimmed, ",", ".", 1), 64)
	if err != nil {
		return fmt.Errorf("parse rate %q: %w", trimmed, err)
	}

	*r = Rate(number)

	return nil
}

type Valute struct {
	NumCode  int    `json:"num_code"  xml:"NumCode"`
	CharCode string `json:"char_code" xml:"CharCode"`
	Value    Rate   `json:"value"     xml:"Value"`
}

func SortByValueDesc(valutes []Valute) {
	sort.Slice(valutes, func(i, j int) bool {
		return valutes[i].Value > valutes[j].Value
	})
}
