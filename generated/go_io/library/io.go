package library

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

type CopyTextRequest struct {
	Text string `json:"text"`
}

type CopyTextResponse struct {
	Text  string `json:"text"`
	Bytes int64  `json:"bytes"`
}

// CopyText demonstrates streaming data through the standard library io API.
func CopyText(request CopyTextRequest) (CopyTextResponse, error) {
	var output bytes.Buffer
	written, err := io.Copy(&output, strings.NewReader(request.Text))
	if err != nil {
		return CopyTextResponse{}, fmt.Errorf("copy text: %w", err)
	}
	return CopyTextResponse{Text: output.String(), Bytes: written}, nil
}

type ReadAllTextRequest struct {
	Text string `json:"text"`
}

type ReadAllTextResponse struct {
	Text  string `json:"text"`
	Bytes int64  `json:"bytes"`
}

// ReadAllText demonstrates reading a value-backed stream to completion.
func ReadAllText(request ReadAllTextRequest) (ReadAllTextResponse, error) {
	contents, err := io.ReadAll(strings.NewReader(request.Text))
	if err != nil {
		return ReadAllTextResponse{}, fmt.Errorf("read all text: %w", err)
	}
	return ReadAllTextResponse{Text: string(contents), Bytes: int64(len(contents))}, nil
}

type ReadLimitedTextRequest struct {
	Text  string `json:"text"`
	Limit int64  `json:"limit"`
}

type ReadLimitedTextResponse struct {
	Text  string `json:"text"`
	Bytes int64  `json:"bytes"`
}

// ReadLimitedText demonstrates reading a value-backed stream up to a byte limit.
func ReadLimitedText(request ReadLimitedTextRequest) (ReadLimitedTextResponse, error) {
	limited := io.LimitReader(strings.NewReader(request.Text), request.Limit)
	contents, err := io.ReadAll(limited)
	if err != nil {
		return ReadLimitedTextResponse{}, fmt.Errorf("read limited text: %w", err)
	}
	return ReadLimitedTextResponse{Text: string(contents), Bytes: int64(len(contents))}, nil
}
