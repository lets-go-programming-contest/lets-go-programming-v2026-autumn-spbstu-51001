package currency

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var errEmptyValue = errors.New("empty currency value")

type Value float64

func (v *Value) UnmarshalText(text []byte) error {
	trimmed := strings.TrimSpace(string(text))
	if trimmed == "" {
		return errEmptyValue
	}

	normalized := strings.ReplaceAll(trimmed, ",", ".")

	parsed, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return fmt.Errorf("parse value %q: %w", trimmed, err)
	}

	*v = Value(parsed)

	return nil
}
