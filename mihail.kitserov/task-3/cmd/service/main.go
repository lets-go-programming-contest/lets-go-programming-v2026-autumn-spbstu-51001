package main

import (
	"flag"

	"github.com/Kreniker/task-3/internal/config"
	"github.com/Kreniker/task-3/internal/currency"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to the config file")
	flag.Parse()

	if *configPath == "" {
		panic("config path is empty")
	}

	cfg := config.Load(*configPath)

	valCurs := currency.LoadValCurs(cfg.InputFile)

	sortedValutes := currency.SortValutesByValueDesc(valCurs)

	currency.SaveValutesJSON(sortedValutes, cfg.OutputFile)
}
