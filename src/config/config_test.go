package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	tempDir := t.TempDir()
	configFile := filepath.Join(tempDir, "config.json")
	
	validJSON := `{
		"claude_base_path": "~/.claude/",
		"antigravity_base_path": "~/.gemini/antigravity"
	}`

	err := os.WriteFile(configFile, []byte(validJSON), 0644)
	if err != nil {
		t.Fatalf("failed to create temp config: %v", err)
	}

	tests := []struct {
		name        string
		path        string
		wantClaude  string
		wantAG      string
		wantErr     bool
	}{
		{
			name:        "Happy Path - Load valid config",
			path:        configFile,
			wantClaude:  ".claude/", // Expecting path expansion relative to home, but for now checking ends with
			wantAG:      ".gemini/antigravity",
			wantErr:     false,
		},
		{
			name:    "Error Case - File not found",
			path:    filepath.Join(tempDir, "nonexistent.json"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Load(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				// Naive check for path expansion - just ensuring it doesn't start with ~ anymore
				if got.ClaudeBasePath[0] == '~' {
					t.Errorf("ClaudeBasePath not expanded: %v", got.ClaudeBasePath)
				}
				if got.AntigravityBasePath[0] == '~' {
					t.Errorf("AntigravityBasePath not expanded: %v", got.AntigravityBasePath)
				}
			}
		})
	}
}
