package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
)

const (
	minTemperature = 15
	maxTemperature = 30
	maxCount       = 1000
	noSolution     = -1
)

var (
	errCount = errors.New("count must be between 1 and 1000")
	errSign  = errors.New("expected >= or <=")
)

type temperatureRange struct {
	lower int
	upper int
}

func (t *temperatureRange) update(sign string, value int) bool {
	switch sign {
	case ">=":
		if value > t.lower {
			t.lower = value
		}
	case "<=":
		if value < t.upper {
			t.upper = value
		}
	default:
		return false
	}

	return true
}

func processDepartment(reader *bufio.Reader, writer *bufio.Writer) error {
	var employeeCount int

	if _, err := fmt.Fscan(reader, &employeeCount); err != nil {
		return fmt.Errorf("read employee count: %w", err)
	}

	if employeeCount < 1 || employeeCount > maxCount {
		return fmt.Errorf("employee count %d: %w", employeeCount, errCount)
	}

	limits := temperatureRange{
		lower: minTemperature,
		upper: maxTemperature,
	}

	for employee := range employeeCount {
		var (
			sign  string
			value int
		)

		if _, err := fmt.Fscan(reader, &sign, &value); err != nil {
			return fmt.Errorf("read requirement %d: %w", employee+1, err)
		}

		if !limits.update(sign, value) {
			return fmt.Errorf("operator %q: %w", sign, errSign)
		}

		result := limits.lower

		if limits.lower > limits.upper {
			result = noSolution
		}

		if _, err := fmt.Fprintln(writer, result); err != nil {
			return fmt.Errorf("write temperature: %w", err)
		}
	}

	return nil
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)

	var departmentCount int

	if _, err := fmt.Fscan(reader, &departmentCount); err != nil {
		log.Print("read department count: ", err)

		return
	}

	if departmentCount < 1 || departmentCount > maxCount {
		log.Printf("department count %d: %v", departmentCount, errCount)

		return
	}

	for department := range departmentCount {
		if err := processDepartment(reader, writer); err != nil {
			log.Printf("department %d: %v", department+1, err)

			break
		}
	}

	if err := writer.Flush(); err != nil {
		log.Print("flush output: ", err)
	}
}
