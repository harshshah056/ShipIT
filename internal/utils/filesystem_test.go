package utils

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnsureDir(t *testing.T) {
	tmpDir := t.TempDir()
	
	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{
			name:    "create single directory",
			path:    filepath.Join(tmpDir, "testdir"),
			wantErr: false,
		},
		{
			name:    "create nested directories",
			path:    filepath.Join(tmpDir, "a", "b", "c"),
			wantErr: false,
		},
		{
			name:    "directory already exists",
			path:    tmpDir,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := EnsureDir(tt.path)
			
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.True(t, DirExists(tt.path))
			}
		})
	}
}

func TestFileExists(t *testing.T) {
	tmpDir := t.TempDir()
	
	// Create a test file
	testFile := filepath.Join(tmpDir, "test.txt")
	err := os.WriteFile(testFile, []byte("test"), 0644)
	require.NoError(t, err)

	tests := []struct {
		name   string
		path   string
		exists bool
	}{
		{
			name:   "file exists",
			path:   testFile,
			exists: true,
		},
		{
			name:   "file does not exist",
			path:   filepath.Join(tmpDir, "nonexistent.txt"),
			exists: false,
		},
		{
			name:   "directory exists (not a file)",
			path:   tmpDir,
			exists: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FileExists(tt.path)
			assert.Equal(t, tt.exists, result)
		})
	}
}

func TestDirExists(t *testing.T) {
	tmpDir := t.TempDir()
	
	// Create a test file
	testFile := filepath.Join(tmpDir, "test.txt")
	err := os.WriteFile(testFile, []byte("test"), 0644)
	require.NoError(t, err)

	tests := []struct {
		name   string
		path   string
		exists bool
	}{
		{
			name:   "directory exists",
			path:   tmpDir,
			exists: true,
		},
		{
			name:   "directory does not exist",
			path:   filepath.Join(tmpDir, "nonexistent"),
			exists: false,
		},
		{
			name:   "file exists (not a directory)",
			path:   testFile,
			exists: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DirExists(tt.path)
			assert.Equal(t, tt.exists, result)
		})
	}
}

func TestWriteFile(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name    string
		path    string
		content string
		wantErr bool
	}{
		{
			name:    "write simple file",
			path:    filepath.Join(tmpDir, "test1.txt"),
			content: "hello world",
			wantErr: false,
		},
		{
			name:    "write file in nested directory",
			path:    filepath.Join(tmpDir, "a", "b", "test2.txt"),
			content: "nested content",
			wantErr: false,
		},
		{
			name:    "write empty file",
			path:    filepath.Join(tmpDir, "empty.txt"),
			content: "",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := WriteFile(tt.path, tt.content)
			
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.True(t, FileExists(tt.path))
				
				// Verify content
				content, err := ReadFile(tt.path)
				require.NoError(t, err)
				assert.Equal(t, tt.content, content)
			}
		})
	}
}

func TestReadFile(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test files
	testFile1 := filepath.Join(tmpDir, "test1.txt")
	err := os.WriteFile(testFile1, []byte("content1"), 0644)
	require.NoError(t, err)

	testFile2 := filepath.Join(tmpDir, "test2.txt")
	err = os.WriteFile(testFile2, []byte(""), 0644)
	require.NoError(t, err)

	tests := []struct {
		name        string
		path        string
		wantContent string
		wantErr     bool
	}{
		{
			name:        "read existing file",
			path:        testFile1,
			wantContent: "content1",
			wantErr:     false,
		},
		{
			name:        "read empty file",
			path:        testFile2,
			wantContent: "",
			wantErr:     false,
		},
		{
			name:    "read nonexistent file",
			path:    filepath.Join(tmpDir, "nonexistent.txt"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content, err := ReadFile(tt.path)
			
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantContent, content)
			}
		})
	}
}

func TestRemoveDir(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a directory with files
	testDir := filepath.Join(tmpDir, "testdir")
	err := os.MkdirAll(filepath.Join(testDir, "subdir"), 0755)
	require.NoError(t, err)
	
	err = os.WriteFile(filepath.Join(testDir, "file.txt"), []byte("test"), 0644)
	require.NoError(t, err)

	// Remove directory
	err = RemoveDir(testDir)
	assert.NoError(t, err)
	assert.False(t, DirExists(testDir))

	// Try to remove nonexistent directory (should not error)
	err = RemoveDir(filepath.Join(tmpDir, "nonexistent"))
	assert.NoError(t, err)
}

func TestCreateSymlink(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a target file
	targetFile := filepath.Join(tmpDir, "target.txt")
	err := os.WriteFile(targetFile, []byte("target content"), 0644)
	require.NoError(t, err)

	// Create symlink
	linkPath := filepath.Join(tmpDir, "link.txt")
	err = CreateSymlink(targetFile, linkPath)
	assert.NoError(t, err)

	// Verify symlink exists
	assert.True(t, FileExists(linkPath))

	// Read through symlink
	content, err := os.ReadFile(linkPath)
	require.NoError(t, err)
	assert.Equal(t, "target content", string(content))

	// Create symlink again (should replace existing)
	err = CreateSymlink(targetFile, linkPath)
	assert.NoError(t, err)
}

