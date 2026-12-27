package dto

const (
	StatusOK    = "ok"
	StatusError = "error"
)

type DataResponse struct {
	Status string `json:"status"`
	Data   any    `json:"data"`
}

type MessageResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type GatewayErrorResponse struct {
	Error GatewayErrorDetail `json:"error"`
}

type GatewayErrorDetail struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code"`
}
