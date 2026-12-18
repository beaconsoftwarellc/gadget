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
	// Code for this error
	Code() codes.Code
}

// TaggedError is an error that has been tagged with a status.Status
type TaggedError interface {
	error
	// Tag for this error
	Tag() string
	// Code for this error
	Code() codes.Code
	// GRPCStatus representation of this error
	// DO NOT REMOVE OR RENAME THIS IS REQUIRED FOR status.Status.FromError
	GRPCStatus() *status.Status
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
		err: base.Err(),
		tag: tag,
		status: status.Newf(base.Code(),
			"[%s]: %s", tag, baseError),
	}
}

// Tag the passed error
func Tag(tag string, base error) TaggedError {
	var (
		hasCode HasCode
	)
	if base == nil {
		return nil
	}
	if errors.As(base, &hasCode) {
		return TagAndCode(tag, hasCode.Code(), base)
	}
	// status does not implement error so could
	// not be passed to this method. It can only be something
	// that is 'status' like e.g. has GRPCStatus
	st, ok := status.FromError(base)
	if st.Code() != codes.Unknown && ok {
		return TagStatus(tag, st)
	}
	return TagAndCode(tag, codes.Unknown, base)
}

// TagAndCode the passed error
func TagAndCode(tag string, code codes.Code, base error) TaggedError {
	if base == nil {
		return nil
	}
	return &taggedError{
		err: base,
		status: status.Newf(code,
			"[%s]: %s", tag, base.Error()),
		tag: tag,
	}
}
