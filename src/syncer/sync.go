package syncer

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func SyncAgents(src, dest string) error {
	// For now, assuming src is a directory containing agents, or we sync specific files?
	// The requirement: "sync this agents/ ... to corresponding claude ... directories"
	// Based on test, we simply copy contents of src to dest?
	// Let's implement recursive copy/sync.

	return copyDir(src, dest)
}

func SyncSkills(src, dest string) error {
	// Similarly for skills
	return copyDir(src, dest)
}

func copyDir(src, dest string) error {
	// Create dest if not exists
	if err := os.MkdirAll(dest, 0755); err != nil {
		return fmt.Errorf("failed to create destination dir: %w", err)
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return fmt.Errorf("failed to read source dir: %w", err)
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		destPath := filepath.Join(dest, entry.Name())

		if entry.IsDir() {
			if err := copyDir(srcPath, destPath); err != nil {
				return err
			}
		} else {
			if err := copyFile(srcPath, destPath); err != nil {
				return err
			}
		}
	}
	return nil
}

func copyFile(src, dest string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, sourceFile); err != nil {
		return fmt.Errorf("failed to copy content: %w", err)
	}

	// Copy permissions
	info, err := os.Stat(src)
	if err == nil {
		os.Chmod(dest, info.Mode())
	}

	return nil
}

// HasNonEmptySubdirectories checks if a directory has non-empty subdirectories at the specified depth.
// Returns true if any subdirectory contains files or directories, along with the list of non-empty subdir names.
func HasNonEmptySubdirectories(path string, maxDepth int) (bool, []string, error) {
	if maxDepth < 1 {
		return false, nil, nil
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil, nil
		}
		return false, nil, fmt.Errorf("failed to read directory: %w", err)
	}

	var nonEmptySubdirs []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		subdirPath := filepath.Join(path, entry.Name())
		subEntries, err := os.ReadDir(subdirPath)
		if err != nil {
			continue
		}

		// Check if subdirectory has any content
		if len(subEntries) > 0 {
			nonEmptySubdirs = append(nonEmptySubdirs, entry.Name())
		}
	}

	return len(nonEmptySubdirs) > 0, nonEmptySubdirs, nil
}

// BackupDirectory creates a timestamped backup of the source directory in backupRoot.
// Creates: backupRoot/persona-backup-YYYYMMDD-HHMMSS/basename(src)/
func BackupDirectory(src, backupRoot string) error {
	timestamp := time.Now().Format("20060102-150405")
	backupDirName := fmt.Sprintf("persona-backup-%s", timestamp)
	backupPath := filepath.Join(backupRoot, backupDirName, filepath.Base(src))

	return copyDir(src, backupPath)
}

// PromptOverwrite prompts the user to overwrite existing configuration.
// Returns true only if user enters 'Y' or 'y'. Any other input returns false (backup).
func PromptOverwrite(dirType string) bool {
	fmt.Printf("Existing %s configuration found. Overwrite? y/n: ", dirType)

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return false
	}

	input = strings.TrimSpace(input)
	return input == "Y" || input == "y"
}

// SyncWithPrompt syncs source to destination with configuration respect.
// If destination has non-empty subdirectories and force is false, prompts user.
// User entering Y/y overwrites; any other input creates a backup first.
func SyncWithPrompt(src, dest, dirType string, force bool) error {
	// Check if destination has non-empty subdirectories
	hasContent, _, err := HasNonEmptySubdirectories(dest, 1)
	if err != nil {
		return fmt.Errorf("failed to check destination: %w", err)
	}

	// If no content or force flag, proceed with sync
	if !hasContent || force {
		// Clear destination before sync (for complete overwrite behavior)
		if hasContent {
			if err := clearDir(dest); err != nil {
				return fmt.Errorf("failed to clear destination: %w", err)
			}
		}
		return copyDir(src, dest)
	}

	// Prompt user for action
	overwrite := PromptOverwrite(dirType)

	if overwrite {
		// Clear destination and sync
		if err := clearDir(dest); err != nil {
			return fmt.Errorf("failed to clear destination: %w", err)
		}
		return copyDir(src, dest)
	}

	// Backup then sync
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}

	if err := BackupDirectory(dest, cwd); err != nil {
		return fmt.Errorf("failed to backup: %w", err)
	}

	// Clear destination after backup, then sync
	if err := clearDir(dest); err != nil {
		return fmt.Errorf("failed to clear destination after backup: %w", err)
	}

	return copyDir(src, dest)
}

// clearDir removes all contents of a directory without removing the directory itself
func clearDir(path string) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		entryPath := filepath.Join(path, entry.Name())
		if err := os.RemoveAll(entryPath); err != nil {
			return fmt.Errorf("failed to remove %s: %w", entryPath, err)
		}
	}

	return nil
}
