package main

import "fmt"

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

		for range employees {
			var (
				operator string
				value    int
			)

			_, err = fmt.Scan(&operator, &value)
			if err != nil {
				return
			}
		}
	}
}
