package syncer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSyncAgents(t *testing.T) {
	srcDir := t.TempDir()
	destDir := t.TempDir()

	// Setup source
	agentFile := filepath.Join(srcDir, "agent.md")
	err := os.WriteFile(agentFile, []byte("agent content"), 0644)
	if err != nil {
		t.Fatalf("failed to create source file: %v", err)
	}

	tests := []struct {
		name    string
		src     string
		dest    string
		wantErr bool
	}{
		{
			name:    "Happy Path - Sync agents",
			src:     srcDir,
			dest:    destDir,
			wantErr: false,
		},
		// Missing src handling could be tested too, assuming logic handles it gracefully or errors
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := SyncAgents(tt.src, tt.dest)
			if (err != nil) != tt.wantErr {
				t.Errorf("SyncAgents() error = %v, wantErr %v", err, tt.wantErr)
			}

			// Verify file existence in dest
			expectedFile := filepath.Join(tt.dest, "agent.md")
			if _, err := os.Stat(expectedFile); os.IsNotExist(err) {
				t.Errorf("Expected file to be synced to %s", expectedFile)
			}
		})
	}
}

func TestSyncSkills(t *testing.T) {
	srcDir := t.TempDir()
	destDir := t.TempDir()

	// Setup source skill dir
	skillDir := filepath.Join(srcDir, "my-skill")
	err := os.Mkdir(skillDir, 0755)
	if err != nil {
		t.Fatal(err)
	}
	skillFile := filepath.Join(skillDir, "SKILL.md")
	os.WriteFile(skillFile, []byte("skill instruction"), 0644)

	tests := []struct {
		name    string
		src     string
		dest    string
		wantErr bool
	}{
		{
			name:    "Happy Path - Sync skills",
			src:     srcDir,
			dest:    destDir,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := SyncSkills(tt.src, tt.dest)
			if (err != nil) != tt.wantErr {
				t.Errorf("SyncSkills() error = %v, wantErr %v", err, tt.wantErr)
			}

			// Verify skill dir existence in dest
			expectedSkillDir := filepath.Join(tt.dest, "my-skill")
			if _, err := os.Stat(expectedSkillDir); os.IsNotExist(err) {
				t.Errorf("Expected skill directory to be synced to %s", expectedSkillDir)
			}

			// Verify skill file
			expectedFile := filepath.Join(expectedSkillDir, "SKILL.md")
			if _, err := os.Stat(expectedFile); os.IsNotExist(err) {
				t.Errorf("Expected skill file to be synced to %s", expectedFile)
			}
		})
	}
}

// ============================================================================
// NEW TESTS FOR CONFIGURATION RESPECT FEATURE
// ============================================================================

// Test 1: HasNonEmptySubdirectories - Empty directory
func TestHasNonEmptySubdirectories_EmptyDir(t *testing.T) {
	emptyDir := t.TempDir()

	hasContent, subdirs, err := HasNonEmptySubdirectories(emptyDir, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if hasContent {
		t.Errorf("expected hasContent=false for empty dir, got true")
	}

	if len(subdirs) != 0 {
		t.Errorf("expected 0 subdirs, got %d: %v", len(subdirs), subdirs)
	}
}

// Test 2: HasNonEmptySubdirectories - Non-empty subdirectories
func TestHasNonEmptySubdirectories_NonEmptySubdirs(t *testing.T) {
	testDir := t.TempDir()

	// Create subdir1 with file
	subdir1 := filepath.Join(testDir, "subdir1")
	os.Mkdir(subdir1, 0755)
	os.WriteFile(filepath.Join(subdir1, "file.txt"), []byte("content"), 0644)

	// Create empty subdir2
	subdir2 := filepath.Join(testDir, "subdir2")
	os.Mkdir(subdir2, 0755)

	hasContent, subdirs, err := HasNonEmptySubdirectories(testDir, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !hasContent {
		t.Errorf("expected hasContent=true, got false")
	}

	if len(subdirs) != 1 {
		t.Fatalf("expected 1 non-empty subdir, got %d: %v", len(subdirs), subdirs)
	}

	if subdirs[0] != "subdir1" {
		t.Errorf("expected subdir1, got %s", subdirs[0])
	}
}

// Test 3: HasNonEmptySubdirectories - Only check 1 level deep
func TestHasNonEmptySubdirectories_OneLevelOnly(t *testing.T) {
	testDir := t.TempDir()

	// Create nested structure: dir/sub1/sub2/file.txt
	sub1 := filepath.Join(testDir, "sub1")
	sub2 := filepath.Join(sub1, "sub2")
	os.MkdirAll(sub2, 0755)
	os.WriteFile(filepath.Join(sub2, "file.txt"), []byte("deep content"), 0644)

	hasContent, subdirs, err := HasNonEmptySubdirectories(testDir, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should detect sub1 as non-empty (it contains sub2)
	if !hasContent {
		t.Errorf("expected hasContent=true, got false")
	}

	if len(subdirs) != 1 || subdirs[0] != "sub1" {
		t.Errorf("expected sub1 only, got %v", subdirs)
	}
}

// Test 4: BackupDirectory - Creates timestamp directory
func TestBackupDirectory_CreatesTimestamp(t *testing.T) {
	srcDir := t.TempDir()
	backupRoot := t.TempDir()

	// Create source content
	os.WriteFile(filepath.Join(srcDir, "test.txt"), []byte("content"), 0644)

	err := BackupDirectory(srcDir, backupRoot)
	if err != nil {
		t.Fatalf("BackupDirectory failed: %v", err)
	}

	// Check that backup directory exists with timestamp pattern
	entries, _ := os.ReadDir(backupRoot)
	if len(entries) != 1 {
		t.Fatalf("expected 1 backup dir, got %d", len(entries))
	}

	backupDirName := entries[0].Name()
	if !strings.HasPrefix(backupDirName, "persona-backup-") {
		t.Errorf("backup dir should start with 'persona-backup-', got %s", backupDirName)
	}

	// Verify timestamp format is parseable (should be like 20260114-220535)
	timestamp := strings.TrimPrefix(backupDirName, "persona-backup-")
	_, err = time.Parse("20060102-150405", timestamp)
	if err != nil {
		t.Errorf("timestamp format invalid: %s, error: %v", timestamp, err)
	}
}

// Test 5: BackupDirectory - Preserves structure and permissions
func TestBackupDirectory_PreservesStructure(t *testing.T) {
	srcDir := t.TempDir()
	backupRoot := t.TempDir()

	// Create nested structure with specific permissions
	subDir := filepath.Join(srcDir, "nested")
	os.Mkdir(subDir, 0755)

	testFile := filepath.Join(subDir, "test.txt")
	os.WriteFile(testFile, []byte("test content"), 0600)

	err := BackupDirectory(srcDir, backupRoot)
	if err != nil {
		t.Fatalf("BackupDirectory failed: %v", err)
	}

	// Find backup directory
	entries, _ := os.ReadDir(backupRoot)
	backupDir := filepath.Join(backupRoot, entries[0].Name(), filepath.Base(srcDir))

	// Verify structure
	backedUpFile := filepath.Join(backupDir, "nested", "test.txt")
	content, err := os.ReadFile(backedUpFile)
	if err != nil {
		t.Fatalf("backed up file not found: %v", err)
	}

	if string(content) != "test content" {
		t.Errorf("content mismatch, got %s", string(content))
	}

	// Verify permissions
	info, _ := os.Stat(backedUpFile)
	if info.Mode().Perm() != 0600 {
		t.Errorf("permissions not preserved, expected 0600, got %o", info.Mode().Perm())
	}
}

// Test 6: BackupDirectory - Multiple backups don't collide
func TestBackupDirectory_MultipleBackups(t *testing.T) {
	srcDir := t.TempDir()
	backupRoot := t.TempDir()

	os.WriteFile(filepath.Join(srcDir, "test.txt"), []byte("v1"), 0644)

	// First backup
	err := BackupDirectory(srcDir, backupRoot)
	if err != nil {
		t.Fatalf("first backup failed: %v", err)
	}

	// Wait to ensure different timestamp
	time.Sleep(1 * time.Second)

	// Second backup
	os.WriteFile(filepath.Join(srcDir, "test.txt"), []byte("v2"), 0644)
	err = BackupDirectory(srcDir, backupRoot)
	if err != nil {
		t.Fatalf("second backup failed: %v", err)
	}

	// Verify two distinct backup directories exist
	entries, _ := os.ReadDir(backupRoot)
	if len(entries) != 2 {
		t.Fatalf("expected 2 backup directories, got %d", len(entries))
	}

	// Verify they have different names
	if entries[0].Name() == entries[1].Name() {
		t.Errorf("backup directories have same name, should be different timestamps")
	}
}

// Test 7: PromptOverwrite - Accepts Y and y
func TestPromptOverwrite_AcceptsY(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"uppercase Y", "Y\n", true},
		{"lowercase y", "y\n", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Mock stdin
			oldStdin := os.Stdin
			defer func() { os.Stdin = oldStdin }()

			r, w, _ := os.Pipe()
			os.Stdin = r

			go func() {
				w.Write([]byte(tt.input))
				w.Close()
			}()

			result := PromptOverwrite("test")
			if result != tt.want {
				t.Errorf("PromptOverwrite() = %v, want %v", result, tt.want)
			}
		})
	}
}

// Test 8: PromptOverwrite - Rejects everything else
func TestPromptOverwrite_RejectsOther(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"lowercase n", "n\n"},
		{"uppercase N", "N\n"},
		{"word backup", "backup\n"},
		{"random text", "anything\n"},
		{"empty", "\n"},
		{"space", " \n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldStdin := os.Stdin
			defer func() { os.Stdin = oldStdin }()

			r, w, _ := os.Pipe()
			os.Stdin = r

			go func() {
				w.Write([]byte(tt.input))
				w.Close()
			}()

			result := PromptOverwrite("test")
			if result != false {
				t.Errorf("PromptOverwrite() = true for input %q, want false", tt.input)
			}
		})
	}
}

// Test 9: SyncWithPrompt - Empty dest skips prompt
func TestSyncWithPrompt_EmptyDestSkipsPrompt(t *testing.T) {
	srcDir := t.TempDir()
	destDir := t.TempDir()

	// Create source content
	os.WriteFile(filepath.Join(srcDir, "test.txt"), []byte("content"), 0644)

	// Create empty dest directory
	os.MkdirAll(destDir, 0755)

	// No stdin setup - if prompt happens, test will hang/fail
	err := SyncWithPrompt(srcDir, destDir, "test", false)
	if err != nil {
		t.Fatalf("SyncWithPrompt failed: %v", err)
	}

	// Verify file was synced
	syncedFile := filepath.Join(destDir, "test.txt")
	if _, err := os.Stat(syncedFile); os.IsNotExist(err) {
		t.Errorf("file not synced to %s", syncedFile)
	}
}

// Test 10: SyncWithPrompt - Force flag skips prompt
func TestSyncWithPrompt_ForceSkipsPrompt(t *testing.T) {
	srcDir := t.TempDir()
	destDir := t.TempDir()

	// Create source
	os.WriteFile(filepath.Join(srcDir, "new.txt"), []byte("new content"), 0644)

	// Create existing content in dest
	destSub := filepath.Join(destDir, "existing")
	os.MkdirAll(destSub, 0755)
	os.WriteFile(filepath.Join(destSub, "old.txt"), []byte("old content"), 0644)

	// No stdin setup - if prompt happens, test will hang
	err := SyncWithPrompt(srcDir, destDir, "test", true)
	if err != nil {
		t.Fatalf("SyncWithPrompt with force failed: %v", err)
	}

	// Verify new content synced
	syncedFile := filepath.Join(destDir, "new.txt")
	if _, err := os.Stat(syncedFile); os.IsNotExist(err) {
		t.Errorf("file not synced to %s", syncedFile)
	}
}

// Test 11: SyncWithPrompt - User chooses backup (non-Y input)
func TestSyncWithPrompt_UserChoosesBackup(t *testing.T) {
	srcDir := t.TempDir()
	destDir := t.TempDir()
	cwd, _ := os.Getwd()

	// Clean up any existing backup directories from previous tests
	cleanupBackups := func() {
		matches, _ := filepath.Glob(filepath.Join(cwd, "persona-backup-*"))
		for _, m := range matches {
			os.RemoveAll(m)
		}
	}
	cleanupBackups()
	defer cleanupBackups()

	// Create source
	os.WriteFile(filepath.Join(srcDir, "new.txt"), []byte("new"), 0644)

	// Create existing content
	destSub := filepath.Join(destDir, "existing")
	os.MkdirAll(destSub, 0755)
	os.WriteFile(filepath.Join(destSub, "old.txt"), []byte("old"), 0644)

	// Mock stdin with "n" response
	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()

	r, w, _ := os.Pipe()
	os.Stdin = r

	go func() {
		w.Write([]byte("n\n"))
		w.Close()
	}()

	err := SyncWithPrompt(srcDir, destDir, "test", false)
	if err != nil {
		t.Fatalf("SyncWithPrompt failed: %v", err)
	}

	// Verify backup was created
	backupPattern := filepath.Join(cwd, "persona-backup-*")
	matches, _ := filepath.Glob(backupPattern)
	if len(matches) == 0 {
		t.Errorf("no backup directory created, expected persona-backup-* in %s", cwd)
	}

	// Verify new content synced
	if _, err := os.Stat(filepath.Join(destDir, "new.txt")); os.IsNotExist(err) {
		t.Errorf("new file not synced")
	}
}

// Test 12: SyncWithPrompt - User chooses overwrite (Y input)
func TestSyncWithPrompt_UserChoosesOverwrite(t *testing.T) {
	srcDir := t.TempDir()
	destDir := t.TempDir()
	cwd, _ := os.Getwd()

	// Clean up any existing backup directories from previous tests
	cleanupBackups := func() {
		matches, _ := filepath.Glob(filepath.Join(cwd, "persona-backup-*"))
		for _, m := range matches {
			os.RemoveAll(m)
		}
	}
	cleanupBackups()
	defer cleanupBackups()

	// Create source
	os.WriteFile(filepath.Join(srcDir, "new.txt"), []byte("new"), 0644)

	// Create existing content
	destSub := filepath.Join(destDir, "existing")
	os.MkdirAll(destSub, 0755)
	existingFile := filepath.Join(destSub, "old.txt")
	os.WriteFile(existingFile, []byte("old"), 0644)

	// Mock stdin with "Y" response
	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()

	r, w, _ := os.Pipe()
	os.Stdin = r

	go func() {
		w.Write([]byte("Y\n"))
		w.Close()
	}()

	err := SyncWithPrompt(srcDir, destDir, "test", false)
	if err != nil {
		t.Fatalf("SyncWithPrompt failed: %v", err)
	}

	// Verify NO backup was created
	backupPattern := filepath.Join(cwd, "persona-backup-*")
	matches, _ := filepath.Glob(backupPattern)
	if len(matches) > 0 {
		t.Errorf("backup directory created when overwrite was chosen")
	}

	// Verify old file is preserved (merge behavior)
	if _, err := os.Stat(existingFile); os.IsNotExist(err) {
		t.Errorf("old file was deleted, should be preserved (merge behavior)")
	}

	// Verify new content synced
	if _, err := os.Stat(filepath.Join(destDir, "new.txt")); os.IsNotExist(err) {
		t.Errorf("new file not synced")
	}
}

// ============================================================================
// RED PHASE: Tests for MERGE behavior (will fail until clearDir() is removed)
// ============================================================================

// Test 13: Merge behavior - preserves destination-only files
func TestMerge_PreservesDestinationOnlyFiles(t *testing.T) {
	srcDir := t.TempDir()
	destDir := t.TempDir()

	// Create source file
	os.WriteFile(filepath.Join(srcDir, "source.txt"), []byte("source"), 0644)

	// Create destination-only file in a subdirectory (to trigger hasContent check)
	destSub := filepath.Join(destDir, "existing")
	os.MkdirAll(destSub, 0755)
	destOnlyFile := filepath.Join(destSub, "dest-only.txt")
	os.WriteFile(destOnlyFile, []byte("dest only"), 0644)

	// Sync with force to skip prompt
	err := SyncWithPrompt(srcDir, destDir, "test", true)
	if err != nil {
		t.Fatalf("SyncWithPrompt failed: %v", err)
	}

	// Verify source file was synced
	if _, err := os.Stat(filepath.Join(destDir, "source.txt")); os.IsNotExist(err) {
		t.Errorf("source file not synced")
	}

	// Verify destination-only file is preserved (THIS WILL FAIL with current override behavior)
	if _, err := os.Stat(destOnlyFile); os.IsNotExist(err) {
		t.Errorf("destination-only file was deleted, should be preserved (merge behavior expected)")
	}
}

// Test 14: Merge behavior - source overwrites destination on conflict
func TestMerge_SourceOverwritesDestination(t *testing.T) {
	srcDir := t.TempDir()
	destDir := t.TempDir()

	// Create same file in both with different content
	os.WriteFile(filepath.Join(srcDir, "conflict.txt"), []byte("source wins"), 0644)
	os.WriteFile(filepath.Join(destDir, "conflict.txt"), []byte("dest loses"), 0644)

	// Sync with force
	err := SyncWithPrompt(srcDir, destDir, "test", true)
	if err != nil {
		t.Fatalf("SyncWithPrompt failed: %v", err)
	}

	// Verify file has source content (should pass even with override behavior)
	content, err := os.ReadFile(filepath.Join(destDir, "conflict.txt"))
	if err != nil {
		t.Fatalf("failed to read conflict file: %v", err)
	}
	if string(content) != "source wins" {
		t.Errorf("expected 'source wins', got '%s'", string(content))
	}
}

// Test 15: Merge behavior - recursive subdirectories
func TestMerge_RecursiveSubdirectories(t *testing.T) {
	srcDir := t.TempDir()
	destDir := t.TempDir()

	// Create nested source structure: src/nested/source.txt
	srcNested := filepath.Join(srcDir, "nested")
	os.MkdirAll(srcNested, 0755)
	os.WriteFile(filepath.Join(srcNested, "source.txt"), []byte("source"), 0644)

	// Create different nested dest structure: dest/other/dest.txt
	destOther := filepath.Join(destDir, "other")
	os.MkdirAll(destOther, 0755)
	destOtherFile := filepath.Join(destOther, "dest.txt")
	os.WriteFile(destOtherFile, []byte("dest"), 0644)

	// Sync with force
	err := SyncWithPrompt(srcDir, destDir, "test", true)
	if err != nil {
		t.Fatalf("SyncWithPrompt failed: %v", err)
	}

	// Verify source structure was synced
	sourceSynced := filepath.Join(destDir, "nested", "source.txt")
	if _, err := os.Stat(sourceSynced); os.IsNotExist(err) {
		t.Errorf("source nested structure not synced")
	}

	// Verify destination nested structure is preserved (THIS WILL FAIL with current override behavior)
	if _, err := os.Stat(destOtherFile); os.IsNotExist(err) {
		t.Errorf("destination nested structure was deleted, should be preserved (merge behavior expected)")
	}
}
