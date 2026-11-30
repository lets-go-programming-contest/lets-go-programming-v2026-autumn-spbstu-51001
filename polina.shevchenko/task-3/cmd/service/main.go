package main

import (
	"flag"

	"github.com/pollinnshh/task-3/internal/config"
	"github.com/pollinnshh/task-3/internal/parser"
)

func main() {
	configPath := flag.String("config", "", "путь до config.yaml")
	flag.Parse()

	settings := config.Load(*configPath)
	valutes := parser.ReadXML(settings["input-file"])

	parser.SortByValueDesc(valutes)
	parser.SaveJSON(settings["output-file"], valutes)
}
