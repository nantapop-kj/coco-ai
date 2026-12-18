package enums

type ErrorCode string

const (
	ErrInvalidJSON         ErrorCode = "invalid_json"
	ErrInvalidRequest      ErrorCode = "invalid_request"
	ErrNotFound            ErrorCode = "not_found"
	ErrInternal            ErrorCode = "internal_error"
	ErrUpstreamUnavailable ErrorCode = "upstream_unavailable"
	ErrUpstreamTimeout     ErrorCode = "upstream_timeout"
)

type AppEnv string

const (
	EnvDev  AppEnv = "dev"
	EnvProd AppEnv = "prod"
)
