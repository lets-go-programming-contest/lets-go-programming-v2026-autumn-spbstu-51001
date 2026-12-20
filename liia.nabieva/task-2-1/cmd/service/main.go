package main

import "fmt"

func main() {
	const minTemperature = 15
	const maxTemperature = 30

	var departmentCount int
	if _, err := fmt.Scan(&departmentCount); err != nil {
		return
	}

	for department := 0; department < departmentCount; department++ {
		var employeeCount int
		if _, err := fmt.Scan(&employeeCount); err != nil {
			return
		}

		low, high := minTemperature, maxTemperature

		for employee := 0; employee < employeeCount; employee++ {

			var sign string
			var temperature int

			if _, err := fmt.Scan(&sign, &temperature); err != nil {
				return
			}

			if sign == ">=" && temperature > low {
				low = temperature
			}
			if sign == "<=" && temperature < high {
				high = temperature
			}
			if low > high {
				fmt.Println(-1)
			} else {
				fmt.Println(low)
			}
		}
	}
}
