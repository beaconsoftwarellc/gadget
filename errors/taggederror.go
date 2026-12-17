package errors

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type taggedError struct {
	status *status.Status
	tag    string
}

func (e taggedError) Error() string {
	return e.status.Message()
}

func (e taggedError) GetTag() string {
	return e.tag
}

func (e taggedError) GetCode() codes.Code {
	return e.status.Code()
}

func (e taggedError) GetStatus() *status.Status {
	return e.status
}

// NewTaggedError creates a new tagged error.
func NewTaggedError(tag string, err error) TaggedError {
	return taggedError{
		status: status.Convert(err),
		tag:    tag,
	}
}
