package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

var errMissingPath = errors.New("both input-file and output-file are required")

type Paths struct {
	Input  string `yaml:"input-file"`
	Output string `yaml:"output-file"`
}

func Read(filename string) (Paths, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return Paths{}, fmt.Errorf("read configuration: %w", err)
	}

	var paths Paths
	if err := yaml.Unmarshal(data, &paths); err != nil {
		return Paths{}, fmt.Errorf("decode YAML %q: %w", filename, err)
	}

	paths.Input = strings.TrimSpace(paths.Input)
	paths.Output = strings.TrimSpace(paths.Output)

	if paths.Input == "" || paths.Output == "" {
		return Paths{}, fmt.Errorf("%s: %w", filename, errMissingPath)
	}

	return paths, nil
}
