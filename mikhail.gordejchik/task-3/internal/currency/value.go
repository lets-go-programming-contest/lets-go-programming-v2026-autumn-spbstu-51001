package currency

import (
	"fmt"
	"strconv"
	"strings"
)

type Value float64

func (v *Value) UnmarshalText(text []byte) error {
	normalized := strings.ReplaceAll(strings.TrimSpace(string(text)), ",", ".")

	parsed, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return fmt.Errorf("parse value %q: %w", string(text), err)
	}

	*v = Value(parsed)

	return nil
}
