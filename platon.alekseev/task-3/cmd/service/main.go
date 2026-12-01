package main

import (
	"flag"

	"github.com/swagainator/task-3/internal/config"
	"github.com/swagainator/task-3/internal/output"
	"github.com/swagainator/task-3/internal/rates"
)

func run(configPath string) error {
	settings, err := config.Load(configPath)
	if err != nil {
		return err
	}

	values, err := rates.ReadXML(settings.InputFile)
	if err != nil {
		return err
	}

	rates.SortByValue(values)

	return output.WriteJSON(settings.OutputFile, values)
}

func main() {
	configPath := flag.String("config", "config.yaml", "path to the YAML config file")
	flag.Parse()

	if err := run(*configPath); err != nil {
		panic(err)
	}
}
