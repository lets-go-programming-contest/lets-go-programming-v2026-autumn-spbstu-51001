package config

import (
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

func Load(path string) map[string]string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	config := map[string]string{}

	err = yaml.Unmarshal(data, &config)
	if err != nil {
		panic(err)
	}

	config["input-file"] = strings.TrimSpace(config["input-file"])
	config["output-file"] = strings.TrimSpace(config["output-file"])

	return config
}
