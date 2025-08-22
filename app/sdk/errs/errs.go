// Package errs provides a simple error response type.
package errs

import (
	"errors"
	"fmt"
)

// ErrCode represents an error code in the system.
type ErrCode struct {
	value string
}

// String returns the value of the error code.
func (ec ErrCode) String() string {
	return ec.value
}

// MarshalText provides support for logging and any marshal needs.
func (ec ErrCode) MarshalText() ([]byte, error) {
	return []byte(ec.value), nil
}

// Equal provides support for the go-cmp package and testing.
func (ec ErrCode) Equal(ec2 ErrCode) bool {
	return ec.value == ec2.value
}

// Error codes.
const (
	InternalServerError = ErrCode{"INTERNAL_SERVER_ERROR"}
	BadRequest          = ErrCode{"BAD_REQUEST"}
	NotFound            = ErrCode{"NOT_FOUND"}
	Unauthorized        = ErrCode{"UNAUTHORIZED"}
	Forbidden           = ErrCode{"FORBIDDEN"}
)

// Error represents an error response.
type Error struct {
	Code    ErrCode `json:"code"`
	Message string  `json:"message"`
}

// Error implements the error interface.
func (e Error) Error() string {
	return e.Message
}

// HTTPStatus returns the HTTP status code for the error.
func (e Error) HTTPStatus() int {
	switch e.Code {
	case BadRequest:
		return 400
	case Unauthorized:
		return 401
	case Forbidden:
		return 403
	case NotFound:
		return 404
	default:
		return 500
	}
}

// Encode implements the web.Encoder interface.
func (e Error) Encode() ([]byte, string, error) {
	return []byte(fmt.Sprintf(`{"error":{"code":"%s","message":"%s"}}`, e.Code, e.Message)), "application/json", nil
}

// New creates a new Error.
func New(code ErrCode, message string) error {
	return Error{
		Code:    code,
		Message: message,
	}
}

// NewInternalServerError creates a new internal server error.
func NewInternalServerError(message string) error {
	return New(InternalServerError, message)
}

// IsError checks if an error is of a specific error code.
func IsError(err error, code ErrCode) bool {
	var e Error
	if errors.As(err, &e) {
		return e.Code == code
	}
	return false
}