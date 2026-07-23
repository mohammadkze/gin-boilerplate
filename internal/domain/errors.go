package domain

import "net/http"

type AppError struct {
	Code    int    `json:"-"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}

var (
	ErrNotFound     = &AppError{Code: http.StatusNotFound, Message: "Resource not found"}
	ErrUnauthorized = &AppError{Code: http.StatusUnauthorized, Message: "Unauthorized"}
	ErrForbidden    = &AppError{Code: http.StatusForbidden, Message: "Forbidden"}
	ErrConflict     = &AppError{Code: http.StatusConflict, Message: "Already exists"}
	ErrInvalidInput = &AppError{Code: http.StatusUnprocessableEntity, Message: "Invalid input"}
	ErrInternal     = &AppError{Code: http.StatusInternalServerError, Message: "Internal server error"}
)

func NewAppError(code int, message string) *AppError {
	return &AppError{Code: code, Message: message}
}
