package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Listen    string    `yaml:"listen"`
	RateLimit RateLimit `yaml:"rate_limit"`
	APIKeys   []string  `yaml:"api_keys"`
	Routes    []Route   `yaml:"routes"`
}

type RateLimit struct {
	RequestsPerSecond float64 `yaml:"requests_per_second"`
	Burst             int     `yaml:"burst"`
}

type Route struct {
	Prefix   string `yaml:"prefix"`
	Upstream string `yaml:"upstream"`
}

func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var c Config
	if err := yaml.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if c.Listen == "" {
		c.Listen = ":8080"
	}
	if len(c.Routes) == 0 {
		return nil, fmt.Errorf("no routes defined")
	}
	for _, r := range c.Routes {
		if r.Prefix == "" || r.Upstream == "" {
			return nil, fmt.Errorf("route needs both prefix and upstream: %+v", r)
		}
	}

	return &c, nil
}
