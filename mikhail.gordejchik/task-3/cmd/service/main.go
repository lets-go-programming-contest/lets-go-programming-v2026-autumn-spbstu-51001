package main

import (
	"flag"

	"github.com/uncharted-bread/task-3/internal/config"
	"github.com/uncharted-bread/task-3/internal/currency"
	"github.com/uncharted-bread/task-3/internal/output"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		panic(err)
	}

	valCurs, err := currency.Load(cfg.InputFile)
	if err != nil {
		panic(err)
	}

	sorted := currency.SortByValueDesc(valCurs.Valutes)

	if err := output.Save(cfg.OutputFile, output.FromValutes(sorted)); err != nil {
		panic(err)
	}
}
