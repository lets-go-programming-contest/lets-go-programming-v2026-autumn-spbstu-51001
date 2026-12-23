package main

import (
	"flag"

	"github.com/sonnesso/task-3/internal/config"
	"github.com/sonnesso/task-3/internal/currency"
	"github.com/sonnesso/task-3/internal/report"
)

func main() {
	filename := flag.String("config", "", "path to the YAML configuration")
	flag.Parse()

	if *filename == "" {
		panic("missing --config")
	}

	paths, err := config.Read(*filename)
	if err != nil {
		panic(err)
	}

	rates, err := currency.Read(paths.Input)
	if err != nil {
		panic(err)
	}

	currency.Sort(rates)

	if err := report.Save(paths.Output, rates); err != nil {
		panic(err)
	}
}
