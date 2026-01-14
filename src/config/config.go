package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	ClaudeBasePath      string `json:"claude_base_path"`
	AntigravityBasePath string `json:"antigravity_base_path"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	cfg.ClaudeBasePath, err = expandPath(cfg.ClaudeBasePath)
	if err != nil {
		return nil, fmt.Errorf("failed to expand claude path: %w", err)
	}

	cfg.AntigravityBasePath, err = expandPath(cfg.AntigravityBasePath)
	if err != nil {
		return nil, fmt.Errorf("failed to expand antigravity path: %w", err)
	}

	return &cfg, nil
}

func expandPath(path string) (string, error) {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, path[2:]), nil
	}
	return path, nil
}
