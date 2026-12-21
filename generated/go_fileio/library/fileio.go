// Package library contains the small value-oriented Go API wrapped by flowgen.
package library

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/nexssp/kernel/xerr"
	"github.com/nexssp/kernel/xfs"
)

// WriteFileRequest is the complete input for one atomic text-file write.
type WriteFileRequest struct {
	Path string `json:"path"`
	Text string `json:"text"`
}

// WriteFileResponse reports what was written. It never contains the text.
type WriteFileResponse struct {
	Path  string `json:"path"`
	Bytes int    `json:"bytes"`
}

// WriteFile creates parent directories, writes text atomically and preserves
// an existing regular file's permission bits. Existing symlinks are rejected.
func WriteFile(request WriteFileRequest) (WriteFileResponse, error) {
	if strings.TrimSpace(request.Path) == "" {
		return WriteFileResponse{}, xerr.BadRequest("write file: path must be a non-empty string")
	}
	if err := os.MkdirAll(filepath.Dir(request.Path), 0o755); err != nil {
		return WriteFileResponse{}, xerr.Internal(
			fmt.Sprintf("write file: create parent directory for %q: %v", request.Path, err), err)
	}
	if err := xfs.WriteFileAtomicPreserveMode(request.Path, []byte(request.Text), 0o644); err != nil {
		return WriteFileResponse{}, xerr.Internal(
			fmt.Sprintf("write file: write %q: %v", request.Path, err), err)
	}
	return WriteFileResponse{Path: request.Path, Bytes: len(request.Text)}, nil
}
