package transform

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds YAML-driven transformation configuration.
type Config struct {
	Rewrite *RewriteConfig   `yaml:"rewrite,omitempty"`
	Headers *HeadersConfig   `yaml:"headers,omitempty"`
	Replace []ReplaceRule    `yaml:"replace,omitempty"`
}

// RewriteConfig rewrites endpoints in interaction attributes.
type RewriteConfig struct {
	Endpoint *EndpointRewrite `yaml:"endpoint,omitempty"`
}

// EndpointRewrite replaces host or URL fragments.
type EndpointRewrite struct {
	From string `yaml:"from"`
	To   string `yaml:"to"`
}

// HeadersConfig manipulates request headers.
type HeadersConfig struct {
	Add    map[string]string `yaml:"add,omitempty"`
	Remove []string          `yaml:"remove,omitempty"`
}

// ReplaceRule mutates payload body at a JSON path.
type ReplaceRule struct {
	Path  string `yaml:"path"`
	Value string `yaml:"value"`
}

// LoadConfig reads transformation config from a YAML file.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read transform config: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse transform config: %w", err)
	}
	return &cfg, nil
}

// FromConfig builds a pipeline from configuration.
func FromConfig(cfg *Config) *Pipeline {
	var transforms []Transform
	if cfg.Rewrite != nil && cfg.Rewrite.Endpoint != nil {
		transforms = append(transforms, &EndpointRewriteTransform{
			From: cfg.Rewrite.Endpoint.From,
			To:   cfg.Rewrite.Endpoint.To,
		})
	}
	if cfg.Headers != nil {
		transforms = append(transforms, &HeaderTransform{
			Add:    cfg.Headers.Add,
			Remove: cfg.Headers.Remove,
		})
	}
	if len(cfg.Replace) > 0 {
		transforms = append(transforms, &PayloadReplaceTransform{Rules: cfg.Replace})
	}
	return NewPipeline(transforms...)
}
