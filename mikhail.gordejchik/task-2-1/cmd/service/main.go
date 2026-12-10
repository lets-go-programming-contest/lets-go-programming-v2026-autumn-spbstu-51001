package main

import (
	"errors"
	"fmt"

	"github.com/uncharted-bread/task-2-1/internal/temperature"
)

const (
	minCount = 1
	maxCount = 1000

	minTemperature = 15
	maxTemperature = 30
)

var errCountOutOfRange = errors.New("count is out of range")

func readCount() (int, error) {
	var count int

	_, err := fmt.Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("reading count: %w", err)
	}

	if count < minCount || count > maxCount {
		return 0, fmt.Errorf("%w [%d, %d]: %d", errCountOutOfRange, minCount, maxCount, count)
	}

	return count, nil
}

func main() {
	departments, err := readCount()
	if err != nil {
		fmt.Println("Invalid departments count:", err)

		return
	}

	for range departments {
		employees, err := readCount()
		if err != nil {
			fmt.Println("Invalid employees count:", err)

			return
		}

		tempRange := temperature.NewRange(minTemperature, maxTemperature)

		for range employees {
			var (
				operator string
				value    int
			)

			_, err = fmt.Scan(&operator, &value)
			if err != nil {
				fmt.Println("Error while reading temperature request:", err)

				return
			}

			tempRange, err = tempRange.Apply(operator, value)
			if err != nil {
				fmt.Println("Error while applying temperature request:", err)

				return
			}

			fmt.Println(tempRange.Optimal())
		}
	}
}
