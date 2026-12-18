package dto

import (
	"encoding/json"
	"io"
)

type UpstreamResponse struct {
	StatusCode  int
	ContentType string
	Body        io.ReadCloser
}

type UpstreamErrorBody struct {
	Error json.RawMessage `json:"error"`
}

type UpstreamErrorDetail struct {
	Message string `json:"message"`
}

type ChatCompletionRequest struct {
	Model    string        `json:"model" validate:"omitempty,max=200"`
	Messages []ChatMessage `json:"messages" validate:"required,min=1,dive"`
	Stream   bool          `json:"stream"`
}

type ChatMessage struct {
	Role    string `json:"role" validate:"required,oneof=system user assistant tool"`
	Content any    `json:"content"`
}

type EmbeddingRequest struct {
	Model string `json:"model" validate:"omitempty,max=200"`
	Input any    `json:"input" validate:"required,min=1"`
}
