package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// Error types for better error handling
var (
	ErrNotFound          = errors.New("resource not found")
	ErrInvalidInput      = errors.New("invalid input")
	ErrDuplicateResource = errors.New("resource already exists")
	ErrInternalServer    = errors.New("internal server error")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")
)

// AppError represents an application error with additional context
type AppError struct {
	Err        error
	Message    string
	Code       string
	StatusCode int
	Context    map[string]interface{}
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Err.Error()
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// Error constructors
func NewNotFoundError(message string, context ...map[string]interface{}) *AppError {
	return &AppError{
		Err:        ErrNotFound,
		Message:    message,
		Code:       "NOT_FOUND",
		StatusCode: http.StatusNotFound,
		Context:    mergeContext(context...),
	}
}

func NewValidationError(message string, context ...map[string]interface{}) *AppError {
	return &AppError{
		Err:        ErrInvalidInput,
		Message:    message,
		Code:       "VALIDATION_ERROR",
		StatusCode: http.StatusBadRequest,
		Context:    mergeContext(context...),
	}
}

func NewInternalError(err error, message string, context ...map[string]interface{}) *AppError {
	return &AppError{
		Err:        fmt.Errorf("internal error: %w", err),
		Message:    message,
		Code:       "INTERNAL_ERROR",
		StatusCode: http.StatusInternalServerError,
		Context:    mergeContext(context...),
	}
}

func NewDuplicateError(message string, context ...map[string]interface{}) *AppError {
	return &AppError{
		Err:        ErrDuplicateResource,
		Message:    message,
		Code:       "DUPLICATE_RESOURCE",
		StatusCode: http.StatusConflict,
		Context:    mergeContext(context...),
	}
}

func mergeContext(contexts ...map[string]interface{}) map[string]interface{} {
	if len(contexts) == 0 {
		return nil
	}
	
	result := make(map[string]interface{})
	for _, ctx := range contexts {
		for k, v := range ctx {
			result[k] = v
		}
	}
	return result
}