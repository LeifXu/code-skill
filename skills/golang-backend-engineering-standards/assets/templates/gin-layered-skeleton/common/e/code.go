package e

import "net/http"

const (
	Success             = 0
	InvalidParams       = 400
	Unauthorized        = 401
	Forbidden           = 403
	NotFound            = 404
	Conflict            = 409
	InternalServerError = 500
)

type codeInfo struct {
	status  int
	message string
}

var codes = map[int]codeInfo{
	Success:             {http.StatusOK, "success"},
	InvalidParams:       {http.StatusBadRequest, "invalid params"},
	Unauthorized:        {http.StatusUnauthorized, "unauthorized"},
	Forbidden:           {http.StatusForbidden, "forbidden"},
	NotFound:            {http.StatusNotFound, "resource not found"},
	Conflict:            {http.StatusConflict, "resource conflict"},
	InternalServerError: {http.StatusInternalServerError, "internal server error"},
}

func lookup(code int) codeInfo {
	if info, ok := codes[code]; ok {
		return info
	}
	return codes[InternalServerError]
}

// HTTPStatus maps a business code to its HTTP status.
func HTTPStatus(code int) int {
	return lookup(code).status
}

// GetMsg returns the default message for a code.
func GetMsg(code int) string {
	return lookup(code).message
}

// NormalizeMsg returns a custom message when provided, otherwise the default.
func NormalizeMsg(code int, message string) string {
	if message != "" {
		return message
	}
	return GetMsg(code)
}

// PublicFailure resolves a registered failure to its client-visible values.
func PublicFailure(code int, message string) (int, int, string) {
	info, ok := codes[code]
	if !ok || code == Success {
		code = InternalServerError
		info = codes[code]
	}
	if info.status >= http.StatusInternalServerError || message == "" {
		message = info.message
	}
	return code, info.status, message
}
