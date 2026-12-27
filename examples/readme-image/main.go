package main

import (
	"net"

	"github.com/fatih/color"

	"github.com/kellegous/poop"
)

func validateListenAddress(address string) error {
	_, _, err := net.SplitHostPort(address)
	return poop.Chain(err)
}

func loadConfig(address string) error {
	return poop.Chain(validateListenAddress(address))
}

func startServer(address string) error {
	return poop.Chain(loadConfig(address))
}

func main() {
	// Preserve ANSI colors when Make captures stderr for the screenshot.
	color.NoColor = false
	if err := startServer("127.0.0.1"); err != nil {
		poop.HitFan(err, poop.UsingTerminator(func(error) {}))
	}
}
