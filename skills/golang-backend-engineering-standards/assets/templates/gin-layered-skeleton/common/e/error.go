package e

import "errors"

// AppError carries a centralized response code and message.
type AppError struct {
	Code    int
	Message string
	Cause   error
}

func (e *AppError) Error() string {
	return NormalizeMsg(e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Cause
}

// New returns a new AppError.
func New(code int, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

// Wrap returns a new AppError wrapping the original cause.
func Wrap(code int, message string, cause error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Cause:   cause,
	}
}

// As extracts an AppError from err if present.
func As(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}
