package errors

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type taggedError struct {
	err    error
	status *status.Status
	tag    string
}

func (e taggedError) Error() string {
	return e.status.Message()
}

func (e taggedError) Tag() string {
	return e.tag
}

func (e taggedError) Code() codes.Code {
	return e.status.Code()
}

func (e taggedError) GRPCStatus() *status.Status {
	return e.status
}

// NewTaggedError creates a new tagged error.
func NewTaggedError(tag string, err error) TaggedError {
	return taggedError{
		err:    err,
		status: status.Convert(err),
		tag:    tag,
	}
}
