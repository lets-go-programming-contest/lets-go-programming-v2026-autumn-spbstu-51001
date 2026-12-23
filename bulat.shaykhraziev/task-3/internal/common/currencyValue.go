package common

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type CurrencyValue uint64

const (
	scale       = 4
	scaleFactor = 10_000
)

var (
	ErrNegativeValue = errors.New("negative numbers cannot be CurrencyValue")
	ErrInvalidFormat = errors.New("currency value must be in <digits>[,<digits>] format")
)

func isDigits(s string) bool {
	if s == "" {
		return false
	}

	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}

	return true
}

func (cv *CurrencyValue) UnmarshalText(b []byte) error {
	text := strings.TrimSpace(string(b))
	if strings.HasPrefix(text, "-") {
		return fmt.Errorf("parse currency value %q: %w", text, ErrNegativeValue)
	}

	intPart, fracPart, hasFrac := strings.Cut(text, ",")
	if !isDigits(intPart) || (hasFrac && !isDigits(fracPart)) {
		return fmt.Errorf("parse currency value %q: %w", text, ErrInvalidFormat)
	}

	// Round half up to scale fractional digits.
	roundUp := false
	if len(fracPart) > scale {
		roundUp = fracPart[scale] >= '5'
		fracPart = fracPart[:scale]
	}

	fracPart += strings.Repeat("0", scale-len(fracPart))

	units, err := strconv.ParseUint(intPart+fracPart, 10, 64)
	if err != nil {
		return fmt.Errorf("parse currency value %q: %w", text, err)
	}

	if roundUp {
		if units == math.MaxUint64 {
			return fmt.Errorf("parse currency value %q: %w", text, strconv.ErrRange)
		}

		units++
	}

	*cv = CurrencyValue(units)

	return nil
}

func (cv CurrencyValue) MarshalJSON() ([]byte, error) {
	v := uint64(cv)

	return fmt.Appendf(nil, "%d.%0*d", v/scaleFactor, scale, v%scaleFactor), nil
}
