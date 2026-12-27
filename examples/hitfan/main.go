package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/kellegous/poop"
)

func foo(root error) error {
	return poop.ChainWith(bar(root), "this is a really long message that is meant to test the table formatter's ability to truncate text")
}

func bar(root error) error {
	return poop.Chain(baz(5, root))
}

func baz(n int, root error) error {
	if n == 0 {
		return root
	}
	return poop.Chain(baz(n-1, root))
}

func main() {
	root := errors.New("n is zero")
	examples := []struct {
		label string
		root  error
	}{
		{"Chained error", poop.Newf("n is zero")},
		{"Plain error", root},
		{"Plain error wrapped with ChainWith", poop.ChainWith(root, "zero has been reached")},
		{"Plain error wrapped with fmt.Errorf", fmt.Errorf("zero has been reached: %w", root)},
	}

	// Keep the default reporter and let HitFan return after each report.
	continueAfterReport := poop.UsingTerminator(func(error) {})
	for i, example := range examples {
		if i > 0 {
			fmt.Fprintln(os.Stderr)
		}
		fmt.Fprintf(os.Stderr, "=== %s ===\n", example.label)
		poop.HitFan(foo(example.root), continueAfterReport)
	}
}
