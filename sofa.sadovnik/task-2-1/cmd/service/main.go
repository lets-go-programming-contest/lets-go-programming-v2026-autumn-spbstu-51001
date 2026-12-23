package main

import (
	"bufio"
	"fmt"
	"os"
)

const (
	minTemperature = 15
	maxTemperature = 30
	maxCount       = 1000
	noSolution     = -1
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

func processDepartment(reader *bufio.Reader, writer *bufio.Writer) bool {
	var k int

	if _, err := fmt.Fscan(reader, &k); err != nil {
		return false
	}

	if k < 1 || k > maxCount {
		return false
	}

	t := temperatureRange{
		lower: minTemperature,
		upper: maxTemperature,
	}

	for i := 0; i < k; i++ {
		var (
			sign  string
			value int
		)

		if _, err := fmt.Fscan(reader, &sign, &value); err != nil {
			return false
		}

		if !t.update(sign, value) {
			return false
		}

		result := t.lower

		if t.lower > t.upper {
			result = noSolution
		}

		if _, err := fmt.Fprintln(writer, result); err != nil {
			return false
		}
	}

	return true
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)

	var n int

	if _, err := fmt.Fscan(reader, &n); err != nil {
		return
	}

	if n < 1 || n > maxCount {
		return
	}

	for i := 0; i < n; i++ {
		if !processDepartment(reader, writer) {
			break
		}
	}

	if err := writer.Flush(); err != nil {
		return
	}
}
