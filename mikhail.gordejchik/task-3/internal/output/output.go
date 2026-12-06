package output

import "github.com/uncharted-bread/task-3/internal/currency"

type Currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

func FromValutes(valutes []currency.Valute) []Currency {
	result := make([]Currency, 0, len(valutes))

	for _, valute := range valutes {
		result = append(result, Currency{
			NumCode:  valute.NumCode,
			CharCode: valute.CharCode,
			Value:    float64(valute.Value),
		})
	}

	return result
}
