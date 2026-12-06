package main

import (
	"flag"

	"github.com/uncharted-bread/task-3/internal/config"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		panic(err)
	}

	_ = cfg
}
