package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteFileWritesRawTextAndReportsBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "output.md")
	text := "# Context\n\nno final newline"
	response, err := WriteFile(WriteFileRequest{Path: path, Text: text})
	if err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if response.Path != path || response.Bytes != len(text) {
		t.Fatalf("WriteFile() response = %#v", response)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(data) != text {
		t.Fatalf("written text = %q, want %q", data, text)
	}
}

func TestWriteFileRejectsEmptyPath(t *testing.T) {
	for _, path := range []string{"", "   "} {
		_, err := WriteFile(WriteFileRequest{Path: path, Text: "text"})
		if err == nil || !strings.Contains(err.Error(), "non-empty") {
			t.Fatalf("WriteFile(path=%q) error = %v, want a path validation error", path, err)
		}
	}
}
