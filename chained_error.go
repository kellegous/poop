package poop

import (
	"bytes"
	"errors"
	"fmt"
	"iter"
)

// ChainedError represents a link in the causal chain of errors.
type ChainedError struct {
	caller
	message string
	next    error
}

func asChainLink(err error) (*ChainedError, bool) {
	//nolint:errorlint // Callers walk the chain themselves and need the type of this exact link.
	link, ok := err.(*ChainedError)
	return link, ok
}

func (e *ChainedError) Error() string {
	for err := range IterChain(e) {
		if cerr, ok := asChainLink(err); ok {
			if m := cerr.message; m != "" {
				return m
			}
		} else {
			return err.Error()
		}
	}
	panic("nil error chain")
}

func (e *ChainedError) Unwrap() error {
	return e.next
}

// Frame returns the frame information for the caller of the error.
// This will be the call frame for the chain link.
func (e *ChainedError) Frame() Frame {
	return e.frame()
}

// Message returns the message that was provided when the error
// was chained. The message is optional and may be empty.
func (e *ChainedError) Message() string {
	return e.message
}

// RootCause returns the first error in the chain.
func (e *ChainedError) RootCause() error {
	var err error
	for {
		next := errors.Unwrap(err)
		if next == nil {
			return err
		}
		err = next
	}
}

func newChainedError(
	next error,
	message string,
	caller caller,
) error {
	return &ChainedError{
		caller:  caller,
		message: message,
		next:    next,
	}
}

// New creates a leaf error with caller information. This is the poop equivalent to `errors.New`.
func New(message string) error {
	return newChainedError(nil, message, callerFunc(0))
}

// Newf is identical to New, but allows formatted messages.
func Newf(format string, args ...any) error {
	return newChainedError(nil, fmt.Sprintf(format, args...), callerFunc(0))
}

// Chain chains err and captures its call site. If err is nil, Chain returns nil.
// When multiple options set the same property, the last one wins.
func Chain(err error, opts ...ChainOption) error {
	return chain(err, opts...)
}

func chain(err error, opts ...ChainOption) error {
	if err == nil {
		return nil
	}
	// Account for the public entry point between chain and the call site.
	const entryPointSkip = 1
	if len(opts) == 0 {
		return newChainedError(err, "", callerFunc(entryPointSkip))
	}
	var config chainOptions
	for _, opt := range opts {
		if opt != nil {
			opt(&config)
		}
	}
	message := config.message
	if config.formatMessage != nil {
		message = config.formatMessage()
	}
	return newChainedError(err, message, callerFunc(entryPointSkip+config.skip))
}

// ChainVal chains the given error and returns the value unchanged.
func ChainVal[T any](val T, err error) (T, error) {
	return val, chain(err)
}

// ChainWith chains the given error with an additional message.
func ChainWith(err error, message string) error {
	return chain(err, WithMessage(message))
}

// ChainWithf is identical to ChainWith, but allows formatted messages.
func ChainWithf(err error, format string, args ...any) error {
	return chain(err, WithMessagef(format, args...))
}

// Fling is an alias for Chain.
func Fling(err error, opts ...ChainOption) error {
	return chain(err, opts...)
}

// FlingVal is an alias for ChainVal.
func FlingVal[T any](val T, err error) (T, error) {
	return val, chain(err)
}

// FlingWith is an alias for ChainWith.
func FlingWith(err error, message string) error {
	return chain(err, WithMessage(message))
}

// FlingWithf is an alias for ChainWithf.
func FlingWithf(err error, format string, args ...any) error {
	return chain(err, WithMessagef(format, args...))
}

// IterChain yields err and follows errors.Unwrap through the chain.
func IterChain(err error) iter.Seq[error] {
	return func(yield func(error) bool) {
		for {
			if !yield(err) {
				return
			}

			err = errors.Unwrap(err)
			if err == nil {
				return
			}
		}
	}
}

// Flatten flattens the chain into a single error with the information
// about the chain in the error message. This is useful in contexts where
// you need to capture everyting in the string returned via Error, like zap
// logging, zap.Error(poop.Flatten(err)).
func Flatten(err error) error {
	pf := PathLastNSegments(2)

	var buf bytes.Buffer
	for e := range IterChain(err) {
		if buf.Len() > 0 {
			buf.WriteString(" → ")
		}
		if cerr, ok := asChainLink(e); ok {
			f := cerr.frame()
			fmt.Fprintf(&buf, "%s(%s:%d)", f.Function, pf(f.File), f.Line)
			if m := cerr.message; m != "" {
				fmt.Fprintf(&buf, " %s", m)
			}
		} else {
			buf.WriteString(e.Error())
		}
	}

	return errors.New(buf.String())
}
