package main

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	SSH   SSHConfig         `yaml:"ssh"`
	Vars  map[string]string `yaml:"vars"`
	Steps []Step            `yaml:"steps"`
}

type SSHConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
}

type Step struct {
	Name    string `yaml:"name"`
	Type    string `yaml:"type"` // "local", "remote", or "upload"
	Command string `yaml:"command"`
	Source  string `yaml:"source"` // for upload type
	Dest    string `yaml:"dest"`   // for upload type
}

func (c *Config) Substitute(input string) string {
	result := input
	// Substitute custom vars
	for name, val := range c.Vars {
		placeholder := fmt.Sprintf("${%s}", name)
		result = strings.ReplaceAll(result, placeholder, val)
	}
	// Substitute SSH defaults
	result = strings.ReplaceAll(result, "${SSH_HOST}", c.SSH.Host)
	result = strings.ReplaceAll(result, "${SSH_USER}", c.SSH.User)
	result = strings.ReplaceAll(result, "${SSH_PASSWORD}", c.SSH.Password)

	return os.ExpandEnv(result) // Also support standard environment variables
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	if config.SSH.Port == 0 {
		config.SSH.Port = 22
	}

	return &config, nil
}
