package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

type Config struct {
	URLs     []string
	Interval time.Duration
	Timeout  time.Duration
}

// file mirrors the JSON, with durations as strings.
type file struct {
	URLs     []string `json:"urls"`
	Interval string   `json:"interval"`
	Timeout  string   `json:"timeout"`
}

func Load(path string) (Config, error) {
	cfgFile, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open config file: %w", err)
	}
	defer cfgFile.Close()

	dec := json.NewDecoder(cfgFile)
	dec.DisallowUnknownFields()

	var f file
	if err := dec.Decode(&f); err != nil {
		return Config{}, fmt.Errorf("decode config file: %w", err)
	}

	interval, err := time.ParseDuration(f.Interval)
	if err != nil {
		return Config{}, fmt.Errorf("parse interval: %w", err)
	}

	timeout, err := time.ParseDuration(f.Timeout)
	if err != nil {
		return Config{}, fmt.Errorf("parse timeout: %w", err)
	}

	if len(f.URLs) == 0 {
		return Config{}, errors.New("no URLs provided")
	}
	if interval <= 0 {
		return Config{}, errors.New("interval must be greater than zero")
	}
	if timeout <= 0 {
		return Config{}, errors.New("timeout must be greater than zero")
	}

	return Config{
		URLs:     f.URLs,
		Interval: interval,
		Timeout:  timeout,
	}, nil
}
