package poop

import (
	"io"
	"os"
)

var defaultReportOptions = ReportOptions{
	reporter:   DefaultReporter,
	terminater: exitTerminator(1),
}

type ReportOptions struct {
	reporter   Reporter
	terminater func(err error)
}

type ReportOption func(*ReportOptions)

type Reporter func(w io.Writer, err error) error

func exitTerminator(status int) func(err error) {
	return func(err error) {
		os.Exit(status)
	}
}

func ExitWithStatus(status int) ReportOption {
	return func(o *ReportOptions) {
		o.terminater = exitTerminator(1)
	}
}

func Panic() ReportOption {
	return func(o *ReportOptions) {
		o.terminater = func(err error) {
			panic(err)
		}
	}
}

// UsingTerminator sets the function called after the reporter succeeds.
// If the function returns, HitFan returns to its caller.
func UsingTerminator(terminator func(err error)) ReportOption {
	return func(o *ReportOptions) {
		o.terminater = terminator
	}
}

func UsingReporter(reporter Reporter) ReportOption {
	return func(o *ReportOptions) {
		o.reporter = reporter
	}
}
