package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	errEmptyConfigPath = errors.New("config path is empty")
	errEmptyInputPath  = errors.New("input-file is empty")
	errEmptyOutputPath = errors.New("output-file is empty")
)

type Config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

func Load(path string) (Config, error) {
	if strings.TrimSpace(path) == "" {
		return Config{}, errEmptyConfigPath
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}

	var settings Config
	if err := yaml.Unmarshal(data, &settings); err != nil {
		return Config{}, fmt.Errorf("parse config %q: %w", path, err)
	}

	settings.InputFile = strings.TrimSpace(settings.InputFile)
	settings.OutputFile = strings.TrimSpace(settings.OutputFile)

	if settings.InputFile == "" {
		return Config{}, errEmptyInputPath
	}

	if settings.OutputFile == "" {
		return Config{}, errEmptyOutputPath
	}

	return settings, nil
}
