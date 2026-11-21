package library

import (
	"fmt"

	"github.com/cespare/xxhash/v2"
)

type HashTextRequest struct {
	Text string `json:"text"`
}

type HashTextResponse struct {
	Hex string `json:"hex"`
}

// HashText demonstrates cespare/xxhash/v2's allocation-free string hash API.
func HashText(request HashTextRequest) HashTextResponse {
	return HashTextResponse{Hex: fmt.Sprintf("%016x", xxhash.Sum64String(request.Text))}
}
