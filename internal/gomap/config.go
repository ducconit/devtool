package gomap

import "fmt"

// Config controls gomap extraction and output density.
type Config struct {
	Tests       bool `yaml:"tests"`
	Unexported  bool `yaml:"unexported"`
	Deps        bool `yaml:"deps"`
	Entrypoints bool `yaml:"entrypoints"`
	MaxFields   int  `yaml:"max_fields"`
	MaxMethods  int  `yaml:"max_methods"`
}

// DefaultConfig returns defaults tuned for compact LLM context.
func DefaultConfig() *Config {
	return &Config{
		Deps:        true,
		Entrypoints: true,
		MaxFields:   12,
	}
}

// Validate ensures numeric bounds on Config are non-negative.
func (c *Config) Validate() error {
	if c == nil {
		return fmt.Errorf("nil gomap config")
	}
	if c.MaxFields < 0 {
		return fmt.Errorf("invalid max_fields %d: must be >= 0", c.MaxFields)
	}
	if c.MaxMethods < 0 {
		return fmt.Errorf("invalid max_methods %d: must be >= 0", c.MaxMethods)
	}
	return nil
}
