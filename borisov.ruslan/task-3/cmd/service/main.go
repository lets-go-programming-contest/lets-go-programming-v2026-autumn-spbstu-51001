package main

import (
	"flag"

	"github.com/RBorisov6/task-3/converter"
)

func main() {
	configPath := flag.String("config", "", "Path to config")
	flag.Parse()

	if *configPath == "" {
		panic("Expected path to config")
	}

	if err := converter.Run(*configPath); err != nil {
		panic(err)
	}
}
