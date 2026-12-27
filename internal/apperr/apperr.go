// Package apperr defines the stable error categories and exit codes used by
// nacos-admin.
package apperr

import (
	"errors"
	"fmt"
)

// Categories.
const (
	CategoryUsage    = "usage"
	CategoryAuth     = "auth"
	CategoryNetwork  = "network"
	CategoryBusiness = "business"
	CategoryInternal = "internal"
)

// Exit codes.
const (
	ExitOK       = 0
	ExitBusiness = 1
	ExitUsage    = 2
	ExitAuth     = 3
	ExitNetwork  = 4
)

// Error is a classified CLI failure.
type Error struct {
	Category   string
	Message    string
	Hint       string
	HTTPStatus int
	NacosCode  *int
}

func (e *Error) Error() string { return e.Category + ": " + e.Message }

// Format renders the single-line error text without the leading "error: ".
func (e *Error) Format() string {
	s := e.Category + ": " + e.Message
	if e.HTTPStatus != 0 || e.NacosCode != nil {
		s += " ("
		first := true
		if e.HTTPStatus != 0 {
			s += fmt.Sprintf("http=%d", e.HTTPStatus)
			first = false
		}
		if e.NacosCode != nil {
			if !first {
				s += " "
			}
			s += fmt.Sprintf("nacos_code=%d", *e.NacosCode)
		}
		s += ")"
	}
	return s
}

// ExitCode returns the process exit code for err (0 for nil).
func ExitCode(err error) int {
	if err == nil {
		return ExitOK
	}
	var ae *Error
	if errors.As(err, &ae) {
		switch ae.Category {
		case CategoryUsage:
			return ExitUsage
		case CategoryAuth:
			return ExitAuth
		case CategoryNetwork:
			return ExitNetwork
		default:
			return ExitBusiness
		}
	}
	return ExitBusiness
}

// As extracts an *Error.
func As(err error) (*Error, bool) {
	var ae *Error
	ok := errors.As(err, &ae)
	return ae, ok
}

// Usage creates a usage error.
func Usage(msg, hint string) *Error {
	return &Error{Category: CategoryUsage, Message: msg, Hint: hint}
}

// Auth creates an authentication error.
func Auth(msg, hint string) *Error {
	return &Error{Category: CategoryAuth, Message: msg, Hint: hint}
}

// Network creates a network error.
func Network(msg, hint string) *Error {
	return &Error{Category: CategoryNetwork, Message: msg, Hint: hint}
}

// Business creates a business/server error.
func Business(msg, hint string) *Error {
	return &Error{Category: CategoryBusiness, Message: msg, Hint: hint}
}

// Internal creates an internal error.
func Internal(msg string) *Error {
	return &Error{Category: CategoryInternal, Message: msg}
}
