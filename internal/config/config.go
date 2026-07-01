package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds all application configuration.
type Config struct {
	OpenAI  OpenAIConfig  `yaml:"openai"`
	IVR     IVRConfig     `yaml:"ivr"`
	Command CommandConfig `yaml:"command"`
	Actions []Action      `yaml:"actions"`
}

// OpenAIConfig holds OpenAI API configuration.
type OpenAIConfig struct {
	BaseURL string `yaml:"base_url"`
	APIKey  string `yaml:"api_key"`
	Model   string `yaml:"model"`
}

// IVRConfig holds IVR behavior settings.
type IVRConfig struct {
	MaxTurns        int    `yaml:"max_turns"`
	MaxSpeechLength int    `yaml:"max_speech_length"`
	ContextLimitMsg string `yaml:"context_limit_msg"`
}

// CommandConfig holds command execution settings.
type CommandConfig struct {
	Enabled   bool     `yaml:"enabled"`
	Whitelist []string `yaml:"whitelist"`
	Timeout   int      `yaml:"timeout"`
}

// Action defines a custom action that can be triggered by the LLM.
type Action struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	ActionType  string `yaml:"action_type"`
	Target      string `yaml:"target"`
}

// Load reads and parses the configuration file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
