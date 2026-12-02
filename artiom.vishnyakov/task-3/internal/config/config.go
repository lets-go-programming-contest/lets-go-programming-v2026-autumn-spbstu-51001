package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config описывает YAML-конфигурацию сервиса.
type Config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

// Load читает YAML-конфигурацию и проверяет обязательные поля.
func Load(path string) Config {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Errorf("read config %q: %w", path, err))
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		panic(fmt.Errorf("decode config %q: %w", path, err))
	}

	if cfg.InputFile == "" || cfg.OutputFile == "" {
		panic("config must contain input-file and output-file")
	}

	return cfg
}
