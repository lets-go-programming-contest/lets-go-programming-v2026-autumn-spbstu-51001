package temperature

type Range struct {
	lower int
	upper int
}

func NewRange() Range {
	return Range{
		lower: 15,
		upper: 30,
	}
}

func (r Range) Apply(operator string, value int) Range {
	switch operator {
	case ">=":
		r.lower = max(r.lower, value)
	case "<=":
		r.upper = min(r.upper, value)
	}

	return r
}

func (r Range) Optimal() int {
	if r.lower > r.upper {
		return -1
	}

	return r.lower
}
