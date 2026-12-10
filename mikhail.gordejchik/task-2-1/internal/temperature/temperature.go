package temperature

import (
	"errors"
	"fmt"
)

const Unreachable = -1

var ErrInvalidOperator = errors.New("operator must be >= or <=")

type Range struct {
	lower int
	upper int
}

func NewRange(lower, upper int) Range {
	return Range{
		lower: lower,
		upper: upper,
	}
}

func (r Range) Apply(operator string, value int) (Range, error) {
	switch operator {
	case ">=":
		r.lower = max(r.lower, value)
	case "<=":
		r.upper = min(r.upper, value)
	default:
		return r, fmt.Errorf("%w, got %q", ErrInvalidOperator, operator)
	}

	return r, nil
}

func (r Range) Optimal() int {
	if r.lower > r.upper {
		return Unreachable
	}

	return r.lower
}
