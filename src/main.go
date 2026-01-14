package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/herujokoutomo/ag-claude-shared-preset/src/config"
	"github.com/herujokoutomo/ag-claude-shared-preset/src/syncer"
)

const helpMessage = `Usage: persona-sync [OPTIONS]

Sync agents/ and skills/ directories to Claude and Antigravity configurations.

Options:
  -c string
        Path to config file (default: ./config.json)
  -force
        Skip prompts and overwrite existing configurations
  -version
        Display version information
  -help
        Display this help message

Examples:
  persona-sync                    # Use default config, prompt on conflicts
  persona-sync -c ~/my-config.json
  persona-sync -force             # Overwrite without prompting

Behavior:
  - Merge: Source files overwrite destination files (source wins on conflict)
  - Files only in destination are preserved (not deleted)
  - If destination has existing content, you'll be prompted to backup first or proceed
  - Backups are created in ./persona-backup-<timestamp>/ in the current directory
  - Use -force to skip all prompts and merge automatically
`

var version = "dev"

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("persona-sync", flag.ContinueOnError)
	fs.SetOutput(stdout)

	configPath := fs.String("c", "", "Path to config file")
	force := fs.Bool("force", false, "Skip prompts and overwrite existing configurations")
	help := fs.Bool("help", false, "Display help message")
	ver := fs.Bool("version", false, "Display version information")

	if err := fs.Parse(args); err != nil {
		return err
	}

	// Handle --version flag
	if *ver {
		fmt.Fprintf(stdout, "persona version: %s\n", version)
		return nil
	}

	// Handle --help flag
	if *help {
		fmt.Fprint(stdout, helpMessage)
		return nil
	}

	// 1. Load Config
	var cfg *config.Config
	var err error

	if *configPath != "" {
		cfg, err = config.Load(*configPath)
	} else {
		// Try default locations? For now, require -c or look in current dir/home
		// Prioritizing local config.json if exists
		localConfig := "config.json"
		if _, statErr := os.Stat(localConfig); statErr == nil {
			cfg, err = config.Load(localConfig)
		} else {
			// Fallback to error if neither provided nor found
			if *configPath == "" {
				// Don't log.Fatal inside run, return error
				return fmt.Errorf("no config file found. Please provide -c or ensure config.json exists in CWD")
			}
		}
	}

	if err != nil {
		return fmt.Errorf("error loading config: %v", err)
	}

	// 2. Validate Source Dirs (Expecting to run from root of repo by default)
	cwd, _ := os.Getwd()
	agentsSrc := filepath.Join(cwd, "agents")
	skillsSrc := filepath.Join(cwd, "skills")

	// 3. Sync Agents to {claude_base_path}/agents
	if _, err := os.Stat(agentsSrc); err == nil {
		agentsDest := filepath.Join(cfg.ClaudeBasePath, "agents")
		fmt.Printf("Syncing agents from %s to %s...\n", agentsSrc, agentsDest)
		if err := syncer.SyncWithPrompt(agentsSrc, agentsDest, "agents", *force); err != nil {
			log.Printf("Error syncing agents: %v", err)
		}
	} else {
		log.Println("No agents/ directory found in current path.")
	}

	// 4. Sync Skills to {claude_base_path}/skills and {antigravity_base_path}/skills
	if _, err := os.Stat(skillsSrc); err == nil {
		// Sync to claude skills
		claudeSkillsDest := filepath.Join(cfg.ClaudeBasePath, "skills")
		fmt.Printf("Syncing skills from %s to %s...\n", skillsSrc, claudeSkillsDest)
		if err := syncer.SyncWithPrompt(skillsSrc, claudeSkillsDest, "skills", *force); err != nil {
			log.Printf("Error syncing skills to Claude: %v", err)
		}

		// Sync to antigravity skills
		antigravitySkillsDest := filepath.Join(cfg.AntigravityBasePath, "skills")
		fmt.Printf("Syncing skills from %s to %s...\n", skillsSrc, antigravitySkillsDest)
		if err := syncer.SyncWithPrompt(skillsSrc, antigravitySkillsDest, "skills", *force); err != nil {
			log.Printf("Error syncing skills to Antigravity: %v", err)
		}
	} else {
		log.Println("No skills/ directory found in current path.")
	}

	fmt.Println("Sync complete!")
	return nil
}
