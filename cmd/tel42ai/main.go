package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"tel42ai/internal/config"
	"tel42ai/internal/engine"
	"tel42ai/internal/llm"
	"tel42ai/internal/telecom"
)

// AGENTS.*.md
func loadAgentPrompt(configDir string) (string, error) {
	var parts []string

	// Read AGENTS.common.md first
	commonPath := filepath.Join(configDir, "AGENTS.common.md")
	if data, err := os.ReadFile(commonPath); err == nil {
		parts = append(parts, string(data))
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("failed to read AGENTS.common.md: %w", err)
	}

	// Read other AGENTS.*.md files
	entries, err := os.ReadDir(configDir)
	if err != nil {
		return "", fmt.Errorf("failed to read config directory: %w", err)
	}

	var agentFiles []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()

		if strings.HasPrefix(name, "AGENTS.") && strings.HasSuffix(name, ".md") && name != "AGENTS.common.md" && name != "AGENTS.md" {
			agentFiles = append(agentFiles, name)
		}
	}

	sort.Strings(agentFiles)

	for _, filename := range agentFiles {
		path := filepath.Join(configDir, filename)
		data, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("failed to read %s: %w", filename, err)
		}
		parts = append(parts, string(data))
	}

	return strings.Join(parts, "\n\n"), nil
}

func main() {
	configDir := flag.String("config-dir", "/etc/tel42ai", "Directory containing config.yaml and AGENTS.*.md")
	testMode := flag.Bool("cli", false, "Run in CLI test mode instead of AGI")
	flag.Parse()

	cfgPath := filepath.Join(*configDir, "config.yaml")
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("Failed to load config from %s: %v", cfgPath, err)
	}

	agentPrompt, err := loadAgentPrompt(*configDir)
	if err != nil {
		log.Fatalf("Failed to load agent prompts: %v", err)
	}

	var tc telecom.Client
	if *testMode {
		log.Println("Running in CLI test mode")
		tc = telecom.NewMockClient()
	} else {
		tc = telecom.NewAGIClient()
	}

	llmClient := llm.NewClient(cfg, agentPrompt)
	ivr := engine.NewEngine(cfg, tc, llmClient)
	ivr.Run(context.Background())
}
