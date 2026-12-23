package main

import (
	"flag"

	"github.com/dassrm/task-3/internal/cbr"
	"github.com/dassrm/task-3/internal/config"
	"github.com/dassrm/task-3/internal/currency"
)

func main() {
	configPath := flag.String("config", "", "path to the yaml config file")

	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		panic(err)
	}

	valutes, err := cbr.LoadValutes(cfg.InputFile)
	if err != nil {
		panic(err)
	}

	err = currency.Save(cfg.OutputFile, currency.SortByValueDescending(currency.Convert(valutes)))
	if err != nil {
		panic(err)
	}
}
