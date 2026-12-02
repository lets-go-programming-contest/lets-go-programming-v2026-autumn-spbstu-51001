package main

import (
	"flag"
	"fmt"

	"github.com/SmirnovaMarya/task-3/internal/config"
	"github.com/SmirnovaMarya/task-3/internal/currency"
	"github.com/SmirnovaMarya/task-3/internal/output"
)

func main() {
	configPath := flag.String("config", "", "path to config file")
	flag.Parse()

	if *configPath == "" {
		panic("config flag is required")
	}

	config, err := config.LoadConfig(*configPath)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Config loaded: input=%q, output=%q\n", config.InputFile, config.OutputFile)

	currencies, err := currency.ReadXML(config.InputFile)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Successfully parsed %d currencies\n", len(currencies))

	sortedCurrencies := currency.SortValutesDesc(currencies)

	if err := output.WriteJSON(config.OutputFile, sortedCurrencies); err != nil {
		panic(err)
	}

	fmt.Printf("Successfully saved currencies to %s\n", config.OutputFile)
}
