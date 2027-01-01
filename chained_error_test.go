package poop

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"strings"
	"testing"
)

func TestError(t *testing.T) {
	tests := []struct {
		Name     string
		Error    error
		Expected string
	}{
		{
			"ChainedError at leaf",
			New("egad"),
			"egad",
		},
		{
			"ChainedError at leaf w/ format",
			Newf("egad %d", 1),
			"egad 1",
		},
		{
			"Unchained error at leaf",
			errors.New("egad"),
			"egad",
		},
		{
			"Single chain w/ unchained at leaf",
			Chain(errors.New("egad")),
			"egad",
		},
		{
			"Long chain w/ unchained at leaf",
			Chain(Chain(Chain(Chain(errors.New("egad"))))),
			"egad",
		},
		{
			"Long chain w/ interstitial message",
			Chain(ChainWith(Chain(errors.New("egad")), "oh noes")),
			"oh noes",
		},
		{
			"Long chain w/ interstitial message",
			Chain(ChainWithf(Chain(errors.New("egad")), "oh noes %d", 1)),
			"oh noes 1",
		},
	}

	for i, test := range tests {
		t.Run(fmt.Sprintf("%d", i), func(t *testing.T) {
			if test.Error.Error() != test.Expected {
				t.Fatalf("expected %q but got %q", test.Expected, test.Error.Error())
			}
		})
	}
}

type serialCaller int

func (c serialCaller) frame() Frame {
	return Frame{
		Function: fmt.Sprintf("func-%d", c),
		File:     fmt.Sprintf("file-%d", c),
		Line:     int(c),
	}
}

func newSerialCaller() func() caller {
	i := 0
	return func() caller {
		i++
		return serialCaller(i)
	}
}

func isSameError(a, b error) bool {
	//nolint:errorlint // Exact identity is sufficient before comparing the error structure.
	if a == b {
		return true
	} else if a == nil || b == nil {
		return false
	}

	ca, aok := asChainLink(a)
	cb, bok := asChainLink(b)
	if aok != bok {
		return false
	} else if aok {
		return ca.message == cb.message &&
			isSameError(ca.next, cb.next) &&
			ca.frame() == cb.frame()
	}

	return a.Error() == b.Error()
}

func describe(err error) string {
	if err == nil {
		return "nil"
	}

	c, ok := asChainLink(err)
	if !ok {
		return fmt.Sprintf("error(%s)", err.Error())
	}
	f := c.frame()
	return fmt.Sprintf(
		"chained(current: %s, caller: [%s,%s,%d], next: %s)",
		c.message,
		f.Function,
		f.File,
		f.Line,
		describe(c.next))
}

type mockCaller Frame

func (c mockCaller) frame() Frame {
	return Frame(c)
}

func TestChain(t *testing.T) {
	tests := []struct {
		Name     string
		ToError  func() error
		Expected error
	}{
		{
			"chained error",
			func() error {
				return New("egad")
			},
			&ChainedError{
				caller: mockCaller(Frame{
					Function: "func-1",
					File:     "file-1",
					Line:     1,
				}),
				message: "egad",
				next:    nil,
			},
		},
		{
			"nil chain",
			func() error {
				return Chain(nil)
			},
			nil,
		},
		{
			"nil chain with message",
			func() error {
				return ChainWith(nil, "oh noes")
			},
			nil,
		},
		{
			"chained",
			func() error {
				return New("egad")
			},
			&ChainedError{
				caller: mockCaller(Frame{
					Function: "func-1",
					File:     "file-1",
					Line:     1,
				}),
				message: "egad",
				next:    nil,
			},
		},
		{
			"chained w/ format",
			func() error {
				return Newf("egad %d", 1)
			},
			&ChainedError{
				caller: mockCaller(Frame{
					Function: "func-1",
					File:     "file-1",
					Line:     1,
				}),
				message: "egad 1",
				next:    nil,
			},
		},
		{
			"chaining an unchained",
			func() error {
				return Chain(errors.New("egad"))
			},
			&ChainedError{
				caller: mockCaller(Frame{
					Function: "func-1",
					File:     "file-1",
					Line:     1,
				}),
				message: "",
				next:    errors.New("egad"),
			},
		},
		{
			"chaining a chain",
			func() error {
				return Chain(New("egad"))
			},
			&ChainedError{
				caller: mockCaller(Frame{
					Function: "func-2",
					File:     "file-2",
					Line:     2,
				}),
				next: &ChainedError{
					caller: mockCaller(Frame{
						Function: "func-1",
						File:     "file-1",
						Line:     1,
					}),
					message: "egad",
					next:    nil,
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			done := setCallerFunc(newSerialCaller())
			defer done()
			if e := test.ToError(); !isSameError(e, test.Expected) {
				t.Fatalf("expected:\n%s\nbut got\n%s", describe(test.Expected), describe(e))
			}
		})
	}
}

func TestChainVal(t *testing.T) {
	tests := []struct {
		Name  string
		Value int
		Error error
	}{
		{"nil error", 42, nil},
		{"unchained error", 42, errors.New("egad")},
		{"chained error", 0, New("egad")},
	}

	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			done := setCallerFunc(newSerialCaller())
			defer done()

			val, err := ChainVal(test.Value, test.Error)
			if val != test.Value {
				t.Errorf("expected value %d but got %d", test.Value, val)
			}

			var expected error
			if test.Error != nil {
				expected = &ChainedError{
					caller: mockCaller(Frame{
						Function: "func-1",
						File:     "file-1",
						Line:     1,
					}),
					next: test.Error,
				}
			}
			if !isSameError(err, expected) {
				t.Fatalf("expected:\n%s\nbut got\n%s", describe(expected), describe(err))
			}
			//nolint:errorlint // ChainVal must retain the original error as its immediate cause.
			if errors.Unwrap(err) != test.Error {
				t.Errorf("expected ChainVal to wrap the original error %v", test.Error)
			}
		})
	}
}

type customError struct {
	msg string
}

func (e *customError) Error() string {
	return e.msg
}

var theError = &customError{msg: "theError"}

func TestIs(t *testing.T) {
	tests := []struct {
		Name  string
		Error error
		Check func(t *testing.T, err error)
	}{
		{
			"single",
			Chain(theError),
			func(t *testing.T, err error) {
				if !errors.Is(err, theError) {
					t.Errorf("expected %v to be %v", err, theError)
				}
			},
		},
		{
			"single_as",
			Chain(theError),
			func(t *testing.T, err error) {
				var cerr *customError
				if !errors.As(err, &cerr) || cerr.msg != "theError" {
					t.Errorf("expected %v to be %v", err, theError)
				}
			},
		},
		{
			"double",
			Chain(Chain(theError)),
			func(t *testing.T, err error) {
				if !errors.Is(err, theError) {
					t.Errorf("expected %v to be %v", err, theError)
				}
			},
		},
		{
			"double_as",
			Chain(Chain(theError)),
			func(t *testing.T, err error) {
				var cerr *customError
				if !errors.As(err, &cerr) || cerr.msg != "theError" {
					t.Errorf("expected %v to be %v", err, theError)
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			test.Check(t, test.Error)
		})
	}
}

func TestChainOptions(t *testing.T) {
	original := errors.New("close failed")
	for _, entry := range []struct {
		name string
		wrap func(error, ...ChainOption) error
	}{
		{"Chain", Chain},
		{"Fling", Fling},
	} {
		t.Run(entry.name, func(t *testing.T) {
			formatted := WithMessagef("closing file %d", 3)
			if err := entry.wrap(nil, formatted, WithSkippedFrames(1)); err != nil {
				t.Fatalf("expected nil, got %v", err)
			}
			_, file, line, _ := runtime.Caller(0)
			err := entry.wrap(original, WithMessage("closing"), formatted, WithSkippedFrames(0))
			var chained *ChainedError
			if !errors.Is(err, original) || !errors.As(err, &chained) {
				t.Fatalf("expected a chained error wrapping the original, got %v", err)
			}
			if got := chained.Message(); got != "closing file 3" {
				t.Errorf("message = %q, want %q", got, "closing file 3")
			}
			if frame := chained.Frame(); frame.File != file || frame.Line != line+1 {
				t.Errorf("expected the direct caller's frame, got %+v", frame)
			}

			err = entry.wrap(original, formatted, WithMessage(""), nil)
			chained, ok := asChainLink(err)
			if !ok {
				t.Fatalf("expected *ChainedError, got %T", err)
			}
			if got := chained.Message(); got != "" {
				t.Errorf("message = %q, want an empty message", got)
			}
		})
	}
}

func TestWithSkippedFramesRejectsNegativeSkip(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected WithSkippedFrames to panic")
		}
	}()
	WithSkippedFrames(-1)
}

func TestChainWithSkippedFramesBeyondStack(t *testing.T) {
	original := errors.New("close failed")
	for _, skip := range []int{1 << 20, math.MaxInt} {
		t.Run(fmt.Sprint(skip), func(t *testing.T) {
			option := WithSkippedFrames(skip)
			if err := Chain(nil, option); err != nil {
				t.Fatalf("Chain(nil, option) = %v, want nil", err)
			}

			defer func() {
				if got := recover(); got != "no caller found" {
					t.Errorf("panic = %v, want %q", got, "no caller found")
				}
			}()
			_ = Chain(original, option)
		})
	}
}

func TestChainEntryPointFrames(t *testing.T) {
	original := errors.New("close failed")

	_, file, line, _ := runtime.Caller(0)
	err := Chain(original)
	checkChainFrame(t, "Chain", err, file, line+1)

	_, file, line, _ = runtime.Caller(0)
	err = Fling(original)
	checkChainFrame(t, "Fling", err, file, line+1)

	_, file, line, _ = runtime.Caller(0)
	_, err = ChainVal(42, original)
	checkChainFrame(t, "ChainVal", err, file, line+1)

	_, file, line, _ = runtime.Caller(0)
	_, err = FlingVal(42, original)
	checkChainFrame(t, "FlingVal", err, file, line+1)

	_, file, line, _ = runtime.Caller(0)
	err = ChainWith(original, "closing file")
	checkChainFrame(t, "ChainWith", err, file, line+1)

	_, file, line, _ = runtime.Caller(0)
	err = FlingWith(original, "closing file")
	checkChainFrame(t, "FlingWith", err, file, line+1)

	_, file, line, _ = runtime.Caller(0)
	err = ChainWithf(original, "closing file %d", 3)
	checkChainFrame(t, "ChainWithf", err, file, line+1)

	_, file, line, _ = runtime.Caller(0)
	err = FlingWithf(original, "closing file %d", 3)
	checkChainFrame(t, "FlingWithf", err, file, line+1)
}

func TestChainWithSkippedFramesFromWrapper(t *testing.T) {
	original := errors.New("close failed")
	_, file, line, _ := runtime.Caller(0)
	err := chainFromWrapper(original)
	checkChainFrame(t, "chainFromWrapper", err, file, line+1)
}

func chainFromWrapper(err error) error {
	return Chain(err, WithSkippedFrames(1))
}

func checkChainFrame(t *testing.T, name string, err error, file string, line int) {
	t.Helper()
	var chained *ChainedError
	if !errors.As(err, &chained) {
		t.Fatalf("%s returned %T, want *ChainedError", name, err)
	}
	if frame := chained.Frame(); frame.File != file || frame.Line != line {
		t.Errorf("%s captured %s:%d, want %s:%d", name, frame.File, frame.Line, file, line)
	}
}

func TestChainWithSkippedFramesFromDefer(t *testing.T) {
	original := errors.New("close failed")
	for _, entry := range []struct {
		name string
		wrap func(error, ...ChainOption) error
	}{
		{"Chain", Chain},
		{"Fling", Fling},
	} {
		t.Run(entry.name, func(t *testing.T) {
			err := chainFromDeferredCleanup(original, entry.wrap)
			if !errors.Is(err, original) {
				t.Fatalf("expected the original error, got %v", err)
			}
			var chained *ChainedError
			if !errors.As(err, &chained) {
				t.Fatalf("expected *ChainedError, got %T", err)
			}
			frame := chained.Frame()
			if !strings.HasSuffix(frame.Function, ".chainFromDeferredCleanup") || frame.Line == 0 {
				t.Fatalf("expected the deferring function's frame, got %+v", frame)
			}
		})
	}
}

func chainFromDeferredCleanup(original error, wrap func(error, ...ChainOption) error) (err error) {
	defer func() {
		err = wrap(original, WithSkippedFrames(0), WithSkippedFrames(1))
	}()
	return nil
}
