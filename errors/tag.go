package errors

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// HasCode exposes functionality for switching from an error to a
// status error
type HasCode interface {
	error
	// GetCode for this error
	GetCode() codes.Code
}

// TaggedError is an error that has been tagged with a status.Status
type TaggedError interface {
	error
	// GetTag for this error
	GetTag() string
	// GetCode for this error
	GetCode() codes.Code
	// GetStatus representation of this error
	GetStatus() *status.Status
}

// TagStatus by recomposing its error and return as a [TaggedError]
func TagStatus(tag string, base *status.Status) TaggedError {
	var (
		err       = base.Err()
		baseError string
	)
	if base.Code() == codes.OK {
		return nil
	}
	if err != nil {
		baseError = err.Error()
	} else {
		baseError = "<empty>"
	}
	return &taggedError{
		tag: tag,
		status: status.Newf(base.Code(),
			"[%s]: %s", tag, baseError),
	}
}

// Tag the passed error
func Tag(tag string, base error) TaggedError {
	var (
		taggedErr TaggedError
		hasCode   HasCode
	)
	if base == nil {
		return nil
	}
	st, ok := status.FromError(base)
	if st.Code() != codes.Unknown && ok {
		return TagStatus(tag, st)
	}
	if errors.As(base, &hasCode) {
		return TagAndCode(tag, hasCode.GetCode(), base)
	}
	if errors.As(base, &taggedErr) {
		return TagAndCode(tag, taggedErr.GetCode(), taggedErr)
	}
	return TagAndCode(tag, codes.Unknown, base)
}

// TagAndCode the passed error
func TagAndCode(tag string, code codes.Code, base error) TaggedError {
	if base == nil {
		return nil
	}
	return &taggedError{
		status: status.Newf(code,
			"[%s]: %s", tag, base.Error()),
		tag: tag,
	}
}
