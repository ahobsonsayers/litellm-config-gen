package main

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"strings"
	"text/template"

	"gopkg.in/yaml.v3"
)

//go:embed templates/config.tmpl.yaml
var templateContent string

type Config struct {
	Providers map[string]Provider `yaml:"providers"`
}

type Provider struct {
	Models  []Model  `yaml:"models"`
	APIKeys []string `yaml:"api_keys"`
}

type Model struct {
	ID   string `yaml:"id"`
	Name string `yaml:"name"`
	RPM  int    `yaml:"rpm"`
	TPM  int    `yaml:"tpm"`
}

func main() {
	// Try to read input.yaml first, then input.yml
	var data []byte
	var err error
	
	// Try input.yaml first
	data, err = os.ReadFile("input.yaml")
	if err != nil {
		if os.IsNotExist(err) {
			// Try input.yml if input.yaml doesn't exist
			data, err = os.ReadFile("input.yml")
			if err != nil {
				if os.IsNotExist(err) {
					log.Fatal("Neither input.yaml nor input.yml found. Please create one with the required structure.")
				}
				log.Fatal(err)
			}
		} else {
			log.Fatal(err)
		}
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		log.Fatal(err)
	}

	if len(config.Providers) == 0 {
		fmt.Println("No providers found in config.yaml. Please add some and run again.")
		os.Exit(0)
	}

	var tmpl *template.Template
	tmpl, err = template.New("config").Parse(templateContent)
	if err != nil {
		log.Fatal(err)
	}

	var output strings.Builder
	err = tmpl.Execute(&output, config)
	if err != nil {
		log.Fatal(err)
	}

	err = os.MkdirAll("output", 0o755)
	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile("output/config.yaml", []byte(output.String()), 0o644)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Print("Config written to output/config.yaml\n")
}
