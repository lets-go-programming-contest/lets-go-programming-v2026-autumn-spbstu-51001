package main

import (
	"flag"

	"github.com/uncharted-bread/task-3/internal/config"
	"github.com/uncharted-bread/task-3/internal/currency"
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

	_ = sorted
}
