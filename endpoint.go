package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

type Endpoint struct {
	Name    string
	URL     string
	Timeout time.Duration
}

type Config struct {
	Endpoints []Endpoint
}

func LoadConfig(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer f.Close()

	var cfg Config
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024), 1024*1024)
	section := ""
	current := Endpoint{}
	lineNo := 0

	flush := func() error {
		if section == "" {
			return nil
		}
		if current.URL == "" {
			return fmt.Errorf("section %q: url is required", section)
		}
		if current.Timeout <= 0 {
			current.Timeout = 3 * time.Second
		}
		cfg.Endpoints = append(cfg.Endpoints, current)
		current = Endpoint{}
		section = ""
		return nil
	}

	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			if !strings.HasSuffix(line, "]") {
				return Config{}, fmt.Errorf("line %d: section header needs a closing bracket", lineNo)
			}
			if err := flush(); err != nil {
				return Config{}, fmt.Errorf("line %d: %w", lineNo, err)
			}
			section = strings.TrimSpace(line[1 : len(line)-1])
			if section == "" {
				return Config{}, fmt.Errorf("line %d: empty section name", lineNo)
			}
			current = Endpoint{Name: section}
			continue
		}
		if section == "" {
			return Config{}, fmt.Errorf("line %d: key outside a section", lineNo)
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			return Config{}, fmt.Errorf("line %d: expected key = value", lineNo)
		}
		key := strings.ToLower(strings.TrimSpace(parts[0]))
		value := strings.TrimSpace(parts[1])
		switch key {
		case "url":
			current.URL = value
		case "timeout":
			d, err := time.ParseDuration(value)
			if err != nil || d <= 0 {
				return Config{}, fmt.Errorf("line %d: invalid timeout %q", lineNo, value)
			}
			current.Timeout = d
		default:
			return Config{}, fmt.Errorf("line %d: unknown key %q", lineNo, key)
		}
	}
	if err := scanner.Err(); err != nil {
		return Config{}, err
	}
	if err := flush(); err != nil {
		return Config{}, err
	}
	if len(cfg.Endpoints) == 0 {
		return Config{}, fmt.Errorf("no endpoints found")
	}
	return cfg, nil
}
