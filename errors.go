package opslevel

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hasura/go-graphql-client"
)

type ErrorCode int

const (
	ErrorUnknown ErrorCode = iota
	ErrorRequestError
	ErrorAPIError
	ErrorResourceNotFound
)

type ClientError struct {
	error
	ErrorCode ErrorCode
}

func NewClientError(code ErrorCode, err error) error {
	return &ClientError{
		error:     err,
		ErrorCode: code,
	}
}

func HandleErrors(opts ...any) error {
	output := (error)(nil)
	for _, opt := range opts {
		switch v := opt.(type) {
		case error:
			if !IsOpsLevelApiError(v) {
				output = errors.Join(output, NewClientError(ErrorRequestError, v))
			} else {
				output = errors.Join(output, v)
			}
		case []Error:
			output = errors.Join(output, HasAPIErrors(v))
		}
	}
	return output
}

func HasAPIErrors(errs []Error) error {
	if len(errs) == 0 {
		return nil
	}

	message := "OpsLevel API Errors:"
	for _, e := range errs {
		if len(e.Path) == 1 && e.Path[0] == "base" {
			e.Path[0] = ""
		}
		message += fmt.Sprintf("\n\t- '%s' %s", strings.Join(e.Path, "."), e.Message)
	}

	return NewClientError(ErrorAPIError, errors.New(message))
}

func IsResourceFound(resource any) error {
	// TODO: Also Check if ID is valid somehow `.Id == ""`
	if resource == nil {
		return NewClientError(ErrorResourceNotFound, fmt.Errorf("resource '%T' not found", resource))
	}
	if casted, ok := resource.(Identifiable); ok && casted.GetID() == "" {
		return NewClientError(ErrorResourceNotFound, fmt.Errorf("resource '%T' not found", resource))
	}
	return nil
}

func ErrIs(err error, code ErrorCode) bool {
	var clientErr *ClientError
	if errors.As(err, &clientErr) {
		if clientErr.ErrorCode == code {
			return true
		}
	}
	return false
}

// IsOpsLevelApiError reports whether err contains a graphql.Errors with a Path.
// It is not a "not found" check. Get functions can build graphql.Errors with a
// Path themselves.
func IsOpsLevelApiError(err error) bool {
	var apiErrs graphql.Errors
	if !errors.As(err, &apiErrs) {
		return false
	}
	for _, hasuraErr := range apiErrs {
		if len(hasuraErr.Path) > 0 {
			return true
		}
	}
	return false
}
