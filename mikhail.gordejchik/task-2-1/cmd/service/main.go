package main

import (
	"fmt"

	"github.com/uncharted-bread/task-2-1/internal/temperature"
)

func main() {
	var departments int

	_, err := fmt.Scan(&departments)
	if err != nil {
		return
	}

	for range departments {
		var employees int

		_, err = fmt.Scan(&employees)
		if err != nil {
			return
		}

		tempRange := temperature.NewRange()

		for range employees {
			var (
				operator string
				value    int
			)

			_, err = fmt.Scan(&operator, &value)
			if err != nil {
				return
			}

			tempRange, err = tempRange.Apply(operator, value)
			if err != nil {
				fmt.Println(err)

				return
			}

			fmt.Println(tempRange.Optimal())
		}
	}
}
