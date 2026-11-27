package retcode

import "gin-layered-skeleton/common/e"

// Response is the unified API response envelope.
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Success returns a success response.
func Success(data interface{}) Response {
	return Response{
		Code:    e.Success,
		Message: e.GetMsg(e.Success),
		Data:    data,
	}
}

// Failure resolves the HTTP status and public response from the same registry.
func Failure(code int, message string) (int, Response) {
	code, status, message := e.PublicFailure(code, message)
	return status, Response{Code: code, Message: message}
}

// Fail returns the public error envelope.
func Fail(code int, message string) Response {
	_, response := Failure(code, message)
	return response
}
