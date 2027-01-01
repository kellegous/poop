package poop

import "fmt"

// ChainOption configures a link created by Chain or Fling.
// A nil option leaves the link unchanged.
type ChainOption func(*chainOptions)

type chainOptions struct {
	message       string
	formatMessage func() string
	skip          int
}

// WithMessage sets the message on the chain link.
func WithMessage(message string) ChainOption {
	return func(opts *chainOptions) {
		opts.message = message
		opts.formatMessage = nil
	}
}

// WithMessagef sets the message using fmt.Sprintf when a link is created.
func WithMessagef(format string, args ...any) ChainOption {
	formatMessage := func() string {
		return fmt.Sprintf(format, args...)
	}
	return func(opts *chainOptions) {
		opts.formatMessage = formatMessage
	}
}

// WithSkippedFrames sets how many frames to skip above the call site.
// Zero captures the call site and one captures its caller.
// WithSkippedFrames panics if n is negative. A skip beyond the stack panics
// when chaining a non-nil error.
func WithSkippedFrames(n int) ChainOption {
	if n < 0 {
		panic("negative caller skip")
	}
	return func(opts *chainOptions) {
		opts.skip = n
	}
}
