package main

import (
	"flag"

	"github.com/restorte/task-3/internal/config"
	"github.com/restorte/task-3/internal/currency"
	"github.com/restorte/task-3/internal/output"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	if *configPath == "" {
		panic("config path is not set: use -config <path>")
	}

	cfg := config.Load(*configPath)
	valutes := currency.ReadXML(cfg.InputFile)
	currency.SortByValueDesc(valutes)
	output.WriteJSON(cfg.OutputFile, valutes)
}
