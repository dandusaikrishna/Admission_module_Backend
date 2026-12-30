// Package errors defines the application's standard error type.
package errors

import (
	"encoding/json"
	"errors"
)

// Kind defines the kind or class of an error.
type Kind uint8

// Transport-agnostic error kinds.
const (
	Other        Kind = iota // Unclassified error
	Internal                 // Internal error
	Conflict                 // Conflict with existing state
	Invalid                  // Invalid input
	NotFound                 // Entity not found
	Unauthorized             // Missing or bad credentials
	Forbidden                // Not permitted
)

var kindNames = [...]string{
	Other:        "unclassified error",
	Internal:     "internal error",
	Conflict:     "conflict",
	Invalid:      "invalid input",
	NotFound:     "entity not found",
	Unauthorized: "unauthorized",
	Forbidden:    "forbidden",
}

// String returns the human-readable name of the kind.
func (k Kind) String() string {
	if int(k) < len(kindNames) {
		return kindNames[k]
	}
	return "unknown error kind"
}

// MarshalJSON encodes the kind as its name.
func (k Kind) MarshalJSON() ([]byte, error) {
	return json.Marshal(k.String())
}

// Error defines a standard application error.
type Error struct {
	Kind       Kind   `json:"kind"`
	Message    string `json:"message"`
	WrappedErr error  `json:"wrapped_err,omitempty"`
}

// Error returns the JSON representation of the error.
func (e *Error) Error() string {
	b, err := json.Marshal(e)
	if err != nil {
		return e.Kind.String() + ": " + e.Message
	}
	return string(b)
}

// Unwrap returns the wrapped error.
func (e *Error) Unwrap() error {
	return e.WrappedErr
}

// MarshalJSON keeps the wrapped error's details: an *Error is nested as an
// object, and any other error is written as its message.
func (e Error) MarshalJSON() ([]byte, error) {
	// alias has the same fields but no methods, which avoids recursion.
	type alias Error

	out := struct {
		alias
		WrappedErr any `json:"wrapped_err,omitempty"`
	}{alias: alias(e)}

	switch wrapped := e.WrappedErr.(type) {
	case nil:
	case *Error:
		out.WrappedErr = wrapped
	default:
		out.WrappedErr = wrapped.Error()
	}

	return json.Marshal(out)
}

// E builds an *Error from any mix of Kind, error and string arguments.
// Arguments of other types are ignored.
func E(args ...interface{}) error {
	e := &Error{}
	for _, arg := range args {
		switch arg := arg.(type) {
		case Kind:
			e.Kind = arg
		case error:
			e.WrappedErr = arg
		case string:
			e.Message = arg
		}
	}
	return e
}

// NewError returns a standard Go error with the given text.
func NewError(e string) error {
	return errors.New(e)
}

// NewInternalServerError creates a new internal server error.
func NewInternalServerError(msg string) error {
	return E(Internal, msg)
}

// NewConflictError creates a new conflict error.
func NewConflictError(msg string) error {
	return E(Conflict, msg)
}

// NewInvalidParamsError creates a new invalid parameters error.
func NewInvalidParamsError(msg string) error {
	return E(Invalid, msg)
}

// NewNotFoundError creates a new not found error.
func NewNotFoundError(msg string) error {
	return E(NotFound, msg)
}

// NewUnauthorizedError creates a new unauthorized error.
func NewUnauthorizedError(msg string) error {
	return E(Unauthorized, msg)
}

// NewForbiddenError creates a new forbidden error.
func NewForbiddenError(msg string) error {
	return E(Forbidden, msg)
}

// As and Is re-export the standard library helpers.
var (
	As = errors.As
	Is = errors.Is
)
