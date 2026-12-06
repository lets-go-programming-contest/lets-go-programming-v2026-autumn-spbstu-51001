package config

import (
	"errors"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

var (
	errInputFileNotSet  = errors.New("input-file is not set in config")
	errOutputFileNotSet = errors.New("output-file is not set in config")
)

type Config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config file: %w", err)
	}

	var cfg Config

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config file: %w", err)
	}

	if cfg.InputFile == "" {
		return Config{}, errInputFileNotSet
	}

	if cfg.OutputFile == "" {
		return Config{}, errOutputFileNotSet
	}

	return cfg, nil
}
