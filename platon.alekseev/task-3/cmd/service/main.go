package main

import (
	"flag"
	"fmt"

	"github.com/swagainator/task-3/internal/config"
	"github.com/swagainator/task-3/internal/output"
	"github.com/swagainator/task-3/internal/rates"
)

func run(configPath string) error {
	settings, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("load settings: %w", err)
	}

	values, err := rates.ReadXML(settings.InputFile)
	if err != nil {
		return fmt.Errorf("read exchange rates: %w", err)
	}

	rates.SortByValue(values)

	if err := output.WriteJSON(settings.OutputFile, values); err != nil {
		return fmt.Errorf("save exchange rates: %w", err)
	}

	return nil
}

func main() {
	configPath := flag.String("config", "config.yaml", "path to the YAML config file")
	flag.Parse()

	if err := run(*configPath); err != nil {
		panic(err)
	}
}
