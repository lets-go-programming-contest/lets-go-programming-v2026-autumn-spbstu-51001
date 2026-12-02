package main

import (
	"flag"

	"github.com/ArtConion/task-3/internal/config"
	"github.com/ArtConion/task-3/internal/parser"
	"github.com/ArtConion/task-3/internal/writer"
)

func main() {
	configPath := flag.String("config", "", "path to YAML config file")
	flag.Parse()

	if *configPath == "" {
		panic("flag -config is required")
	}

	cfg := config.Load(*configPath)

	doc := parser.Load(cfg.InputFile)
	currencies := parser.SortAndConvert(doc)

	if err := writer.WriteJSON(cfg.OutputFile, currencies); err != nil {
		panic(err)
	}
}
