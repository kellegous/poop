package poop

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
)

// LocationFormatter formats a call frame into a location string for slog output.
type LocationFormatter func(Frame) string

// ChainValueOption configures how a ChainValue or ChainAttr formats an error chain.
type ChainValueOption func(*chainValue)

// ChainValueWithLocationFormatter sets the LocationFormatter used to format
// call frames in the error chain. It panics if f is nil.
func ChainValueWithLocationFormatter(f LocationFormatter) ChainValueOption {
	if f == nil {
		panic("nil location formatter")
	}
	return func(a *chainValue) {
		a.locFmt = f
	}
}

var pathFormatter = PathLastNSegments(2)

func defaultLocationFormatter(f Frame) string {
	return fmt.Sprintf("%s(%s:%d)", OmitImportPath(f.Function), pathFormatter(f.File), f.Line)
}

// ChainAttr returns a slog.Attr with the given key whose value formats the
// error chain of err for both text and JSON slog handlers. If err is nil or
// does not contain a ChainedError, it returns an empty slog.Attr{} so handlers
// omit the attribute.
func ChainAttr(key string, err error, opts ...ChainValueOption) slog.Attr {
	if err == nil || !hasChainedError(err) {
		return slog.Attr{}
	}
	return slog.Attr{
		Key:   key,
		Value: ChainValue(err, opts...),
	}
}

func hasChainedError(err error) bool {
	for e := range IterChain(err) {
		if _, ok := e.(*ChainedError); ok {
			return true
		}
	}
	return false
}

// ChainValue returns a lazy slog.Value that formats the error chain of err
// as an arrow-separated string for text handlers and as a JSON array of
// location/message objects for JSON handlers. If err is nil, it returns a nil
// slog.Value.
func ChainValue(err error, opts ...ChainValueOption) slog.Value {
	if err == nil {
		return slog.AnyValue(nil)
	}

	a := chainValue{
		err:    err,
		locFmt: defaultLocationFormatter,
	}
	for _, opt := range opts {
		opt(&a)
	}

	return slog.AnyValue(&a)
}

type chainValue struct {
	err    error
	locFmt LocationFormatter
}

func (e *chainValue) LogValue() slog.Value {
	links := errorChain{}
	for err := range IterChain(e.err) {
		if cerr, ok := err.(*ChainedError); ok {
			loc := e.locFmt(cerr.frame())
			if loc == "" && cerr.message == "" {
				continue
			}
			links = append(links, linkAttr{
				Location: loc,
				Message:  cerr.message,
			})
		} else {
			links = append(links, linkAttr{
				Message: err.Error(),
			})
		}
	}
	return slog.AnyValue(links)
}

type errorChain []linkAttr

func (c errorChain) MarshalText() ([]byte, error) {
	var buf bytes.Buffer
	for _, link := range c {
		if link.Message == "" && link.Location == "" {
			continue
		}
		if buf.Len() > 0 {
			buf.WriteString(" → ")
		}
		if link.Message != "" {
			buf.WriteString(link.Message)
			if link.Location != "" {
				buf.WriteByte(' ')
			}
		}
		if link.Location != "" {
			buf.WriteString(link.Location)
		}
	}
	return buf.Bytes(), nil
}

func (c errorChain) String() string {
	b, _ := c.MarshalText()
	return string(b)
}

func (c errorChain) MarshalJSON() ([]byte, error) {
	return json.Marshal([]linkAttr(c))
}

type linkAttr struct {
	Location string `json:"location,omitempty"`
	Message  string `json:"message,omitempty"`
}
