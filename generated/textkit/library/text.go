package library

import (
	"context"
	"errors"
	"strings"
)

var ErrEmptyText = errors.New("text is empty")

type NormalizeRequest struct {
	Text string `json:"text"`
}

type NormalizeResponse struct {
	Text string `json:"text"`
}

// Normalize is intentionally a plain package-level function for the generator.
func Normalize(ctx context.Context, request NormalizeRequest) (NormalizeResponse, error) {
	if err := ctx.Err(); err != nil {
		return NormalizeResponse{}, err
	}
	text := strings.ToLower(strings.Join(strings.Fields(request.Text), " "))
	if text == "" {
		return NormalizeResponse{}, ErrEmptyText
	}
	return NormalizeResponse{Text: text}, nil
}

type CountWordsRequest struct {
	Text string `json:"text"`
}

type CountWordsResponse struct {
	Count int `json:"count"`
}

// CountWords demonstrates a simple request/response function without an error return.
func CountWords(request CountWordsRequest) CountWordsResponse {
	return CountWordsResponse{Count: len(strings.Fields(request.Text))}
}
