package dto

type HealthResponse struct {
	Status string       `json:"status"`
	Server string       `json:"server"`
	Ollama OllamaHealth `json:"ollama"`
	Queue  QueueHealth  `json:"queue"`
}

type OllamaHealth struct {
	Status  string `json:"status"`
	Version string `json:"version,omitempty"`
}

type QueueHealth struct {
	MaxConcurrency int `json:"maxConcurrency"`
}

type OllamaVersion struct {
	Version string `json:"version"`
}
