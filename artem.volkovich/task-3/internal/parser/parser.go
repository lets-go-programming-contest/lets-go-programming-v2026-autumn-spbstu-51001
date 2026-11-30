package parser

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"golang.org/x/net/html/charset"
	"gopkg.in/yaml.v3"
)

const (
	outputDirPermission os.FileMode = 0o755
	jsonFilePermission  os.FileMode = 0o600
)


func getFilenames(yamlPath string) (string, string) {
	data, err := os.ReadFile(yamlPath)
	if err != nil {
		panic(fmt.Errorf("error while reading config %q\n %w", yamlPath, err))
	}

	var config Config

	err = yaml.Unmarshal(data, &config)
	if err != nil {
		panic(err)
	}

	return config.InputFile, config.OutputFile
}

func parseXML(inputFilename string) ValCurs {
	data, err := os.ReadFile(inputFilename)
	if err != nil {
		panic(err)
	}

	var fileData ValCurs

	decoder := xml.NewDecoder(bytes.NewReader(data))

	decoder.CharsetReader = charset.NewReaderLabel

	err = decoder.Decode(&fileData)
	if err != nil {
		panic(err)
	}

	return fileData
}


func Parser(yamlString string) {
	inputPath, outputPath := getFilenames(yamlString)
	currencies := parseXML(inputPath)
	sort.Slice(currencies.Valutes, func(i, j int) bool {
		valueL := currencies.Valutes[i].Value
		valueR := currencies.Valutes[j].Value

		return valueL > valueR
	})
	writeJSON(outputPath, currencies)
}

func writeJSON(outputFilename string, currencies ValCurs) {
	result := make([]ValJSON, 0, len(currencies.Valutes))
	for _, valute := range currencies.Valutes {
		result = append(result, ValJSON{
			NumCode:  valute.NumCode,
			CharCode: valute.CharCode,
			Value:    float64(valute.Value),
		})
	}

	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		panic(err)
	}

	dir := filepath.Dir(outputFilename)

	err = os.MkdirAll(dir, outputDirPermission)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(outputFilename, data, jsonFilePermission)
	if err != nil {
		panic(err)
	}
}
