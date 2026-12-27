package poop

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

type pathSerialCaller int

func (c pathSerialCaller) frame() Frame {
	return Frame{
		Function: fmt.Sprintf("example.com/app/pkg.func%d", c),
		File:     fmt.Sprintf("/workspace/app/pkg/file%d.go", c),
		Line:     int(c) * 10,
	}
}

func newPathSerialCaller() func() caller {
	i := 0
	return func() caller {
		i++
		return pathSerialCaller(i)
	}
}

func TestChainValue(t *testing.T) {
	tests := []struct {
		name         string
		makeErr      func() error
		opts         []ChainValueOption
		expectedText string
		expectedJSON string
	}{
		{
			name: "nil error",
			makeErr: func() error {
				return nil
			},
			expectedText: `level=ERROR msg=failed chain=<nil>`,
			expectedJSON: `{"level":"ERROR","msg":"failed","chain":null}`,
		},
		{
			name: "plain error",
			makeErr: func() error {
				return errors.New("egad")
			},
			expectedText: `level=ERROR msg=failed chain=egad`,
			expectedJSON: `{"level":"ERROR","msg":"failed","chain":[{"message":"egad"}]}`,
		},
		{
			name: "fmt.Errorf wrapped plain error",
			makeErr: func() error {
				return fmt.Errorf("outer: %w", errors.New("inner"))
			},
			expectedText: `level=ERROR msg=failed chain="outer: inner → inner"`,
			expectedJSON: `{"level":"ERROR","msg":"failed","chain":[{"message":"outer: inner"},{"message":"inner"}]}`,
		},
		{
			name: "single poop leaf error",
			makeErr: func() error {
				return New("egad")
			},
			expectedText: `level=ERROR msg=failed chain="egad pkg.func1(pkg/file1.go:10)"`,
			expectedJSON: `{"level":"ERROR","msg":"failed","chain":[{"location":"pkg.func1(pkg/file1.go:10)","message":"egad"}]}`,
		},
		{
			name: "chained plain error",
			makeErr: func() error {
				return Chain(errors.New("egad"))
			},
			expectedText: `level=ERROR msg=failed chain="pkg.func1(pkg/file1.go:10) → egad"`,
			expectedJSON: `{"level":"ERROR","msg":"failed","chain":[{"location":"pkg.func1(pkg/file1.go:10)"},{"message":"egad"}]}`,
		},
		{
			name: "chainWith wrapping plain error uses leaf message",
			makeErr: func() error {
				return ChainWith(errors.New("root cause"), "outer context")
			},
			expectedText: `level=ERROR msg=failed chain="outer context pkg.func1(pkg/file1.go:10) → root cause"`,
			expectedJSON: `{"level":"ERROR","msg":"failed","chain":[{"location":"pkg.func1(pkg/file1.go:10)","message":"outer context"},{"message":"root cause"}]}`,
		},
		{
			name: "multi-link chain with plain leaf",
			makeErr: func() error {
				return Chain(Chain(errors.New("egad")))
			},
			expectedText: `level=ERROR msg=failed chain="pkg.func2(pkg/file2.go:20) → pkg.func1(pkg/file1.go:10) → egad"`,
			expectedJSON: `{"level":"ERROR","msg":"failed","chain":[{"location":"pkg.func2(pkg/file2.go:20)"},{"location":"pkg.func1(pkg/file1.go:10)"},{"message":"egad"}]}`,
		},
		{
			name: "multi-link chain with interstitial message and poop leaf",
			makeErr: func() error {
				return Chain(ChainWith(Chain(New("root cause")), "mid context"))
			},
			expectedText: `level=ERROR msg=failed chain="pkg.func4(pkg/file4.go:40) → mid context pkg.func3(pkg/file3.go:30) → pkg.func2(pkg/file2.go:20) → root cause pkg.func1(pkg/file1.go:10)"`,
			expectedJSON: `{"level":"ERROR","msg":"failed","chain":[{"location":"pkg.func4(pkg/file4.go:40)"},{"location":"pkg.func3(pkg/file3.go:30)","message":"mid context"},{"location":"pkg.func2(pkg/file2.go:20)"},{"location":"pkg.func1(pkg/file1.go:10)","message":"root cause"}]}`,
		},
		{
			name: "chain with fmt.Errorf wrapped error",
			makeErr: func() error {
				return Chain(fmt.Errorf("outer: %w", errors.New("inner")))
			},
			expectedText: `level=ERROR msg=failed chain="pkg.func1(pkg/file1.go:10) → outer: inner → inner"`,
			expectedJSON: `{"level":"ERROR","msg":"failed","chain":[{"location":"pkg.func1(pkg/file1.go:10)"},{"message":"outer: inner"},{"message":"inner"}]}`,
		},
		{
			name: "custom location formatter",
			makeErr: func() error {
				return Chain(New("egad"))
			},
			opts: []ChainValueOption{
				ChainValueWithLocationFormatter(func(f Frame) string {
					return fmt.Sprintf("%s:%d", PathBase(f.File), f.Line)
				}),
			},
			expectedText: `level=ERROR msg=failed chain="file2.go:20 → egad file1.go:10"`,
			expectedJSON: `{"level":"ERROR","msg":"failed","chain":[{"location":"file2.go:20"},{"location":"file1.go:10","message":"egad"}]}`,
		},
		{
			name: "custom location formatter returning empty skips empty links",
			makeErr: func() error {
				return ChainWith(Chain(New("root")), "outer")
			},
			opts: []ChainValueOption{
				ChainValueWithLocationFormatter(func(Frame) string {
					return ""
				}),
			},
			expectedText: `level=ERROR msg=failed chain="outer → root"`,
			expectedJSON: `{"level":"ERROR","msg":"failed","chain":[{"message":"outer"},{"message":"root"}]}`,
		},
		{
			name: "all links skipped produces empty JSON array",
			makeErr: func() error {
				return &ChainedError{
					caller: mockCaller(Frame{Function: "f", File: "a.go", Line: 1}),
				}
			},
			opts: []ChainValueOption{
				ChainValueWithLocationFormatter(func(Frame) string {
					return ""
				}),
			},
			expectedText: `level=ERROR msg=failed chain=""`,
			expectedJSON: `{"level":"ERROR","msg":"failed","chain":[]}`,
		},
		{
			name: "short path",
			makeErr: func() error {
				return &ChainedError{
					caller: mockCaller(Frame{
						Function: "shortFunc",
						File:     "main.go",
						Line:     7,
					}),
					message: "leaf",
				}
			},
			expectedText: `level=ERROR msg=failed chain="leaf shortFunc(main.go:7)"`,
			expectedJSON: `{"level":"ERROR","msg":"failed","chain":[{"location":"shortFunc(main.go:7)","message":"leaf"}]}`,
		},
	}

	handlerOpts := &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			done := setCallerFunc(newPathSerialCaller())
			defer done()

			err := test.makeErr()
			val := ChainValue(err, test.opts...)

			t.Run("text", func(t *testing.T) {
				var buf bytes.Buffer
				logger := slog.New(slog.NewTextHandler(&buf, handlerOpts))
				logger.Error("failed", "chain", val)

				got := strings.TrimSpace(buf.String())
				if got != test.expectedText {
					t.Fatalf("expected:\n%s\nbut got:\n%s", test.expectedText, got)
				}
			})

			t.Run("json", func(t *testing.T) {
				var buf bytes.Buffer
				logger := slog.New(slog.NewJSONHandler(&buf, handlerOpts))
				logger.Error("failed", "chain", val)

				got := strings.TrimSpace(buf.String())
				if got != test.expectedJSON {
					t.Fatalf("expected:\n%s\nbut got:\n%s", test.expectedJSON, got)
				}
			})
		})
	}
}

func TestChainAttr(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		makeErr      func() error
		opts         []ChainValueOption
		expectedKey  string
		expectedText string
		expectedJSON string
	}{
		{
			name: "nil error is omitted",
			key:  "chain",
			makeErr: func() error {
				return nil
			},
			expectedKey:  "",
			expectedText: `level=ERROR msg=failed`,
			expectedJSON: `{"level":"ERROR","msg":"failed"}`,
		},
		{
			name: "plain error is omitted",
			key:  "chain",
			makeErr: func() error {
				return errors.New("egad")
			},
			expectedKey:  "",
			expectedText: `level=ERROR msg=failed`,
			expectedJSON: `{"level":"ERROR","msg":"failed"}`,
		},
		{
			name: "fmt.Errorf wrapped plain error is omitted",
			key:  "chain",
			makeErr: func() error {
				return fmt.Errorf("outer: %w", errors.New("inner"))
			},
			expectedKey:  "",
			expectedText: `level=ERROR msg=failed`,
			expectedJSON: `{"level":"ERROR","msg":"failed"}`,
		},
		{
			name: "fmt.Errorf wrapping poop error is included",
			key:  "chain",
			makeErr: func() error {
				return fmt.Errorf("outer: %w", New("inner"))
			},
			expectedKey:  "chain",
			expectedText: `level=ERROR msg=failed chain="outer: inner → inner pkg.func1(pkg/file1.go:10)"`,
			expectedJSON: `{"level":"ERROR","msg":"failed","chain":[{"message":"outer: inner"},{"location":"pkg.func1(pkg/file1.go:10)","message":"inner"}]}`,
		},
		{
			name: "chained error with custom key",
			key:  "error_chain",
			makeErr: func() error {
				return Chain(errors.New("egad"))
			},
			expectedKey:  "error_chain",
			expectedText: `level=ERROR msg=failed error_chain="pkg.func1(pkg/file1.go:10) → egad"`,
			expectedJSON: `{"level":"ERROR","msg":"failed","error_chain":[{"location":"pkg.func1(pkg/file1.go:10)"},{"message":"egad"}]}`,
		},
		{
			name: "chained error with custom location formatter",
			key:  "chain",
			makeErr: func() error {
				return Chain(New("egad"))
			},
			opts: []ChainValueOption{
				ChainValueWithLocationFormatter(func(f Frame) string {
					return fmt.Sprintf("%s:%d", PathBase(f.File), f.Line)
				}),
			},
			expectedKey:  "chain",
			expectedText: `level=ERROR msg=failed chain="file2.go:20 → egad file1.go:10"`,
			expectedJSON: `{"level":"ERROR","msg":"failed","chain":[{"location":"file2.go:20"},{"location":"file1.go:10","message":"egad"}]}`,
		},
	}

	handlerOpts := &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			done := setCallerFunc(newPathSerialCaller())
			defer done()

			err := test.makeErr()
			attr := ChainAttr(test.key, err, test.opts...)
			if attr.Key != test.expectedKey {
				t.Fatalf("expected attr key %q, got %q", test.expectedKey, attr.Key)
			}

			t.Run("text", func(t *testing.T) {
				var buf bytes.Buffer
				logger := slog.New(slog.NewTextHandler(&buf, handlerOpts))
				logger.Error("failed", attr)

				got := strings.TrimSpace(buf.String())
				if got != test.expectedText {
					t.Fatalf("expected:\n%s\nbut got:\n%s", test.expectedText, got)
				}
			})

			t.Run("json", func(t *testing.T) {
				var buf bytes.Buffer
				logger := slog.New(slog.NewJSONHandler(&buf, handlerOpts))
				logger.Error("failed", attr)

				got := strings.TrimSpace(buf.String())
				if got != test.expectedJSON {
					t.Fatalf("expected:\n%s\nbut got:\n%s", test.expectedJSON, got)
				}
			})
		})
	}
}

func TestChainValueLazyEvaluation(t *testing.T) {
	done := setCallerFunc(newPathSerialCaller())
	defer done()

	called := false
	val := ChainValue(
		New("egad"),
		ChainValueWithLocationFormatter(func(f Frame) string {
			called = true
			return defaultLocationFormatter(f)
		}),
	)

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{
		Level: slog.LevelError,
	}))
	logger.Debug("ignored", "chain", val)

	if called {
		t.Fatalf("expected location formatter not to be called when log level is disabled")
	}
}

func TestChainValueWithNilLocationFormatterPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic for nil location formatter")
		}
	}()
	_ = ChainValueWithLocationFormatter(nil)
}
