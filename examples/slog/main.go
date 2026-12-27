package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/kellegous/poop"
)

func queryDB(id int) error {
	return poop.Chain(fmt.Errorf("connection refused for user %d: %w", id, errors.New("dial tcp 127.0.0.1:5432")))
}

func loadUser(id int) error {
	return poop.ChainWith(queryDB(id), "failed to load user")
}

func handleRequest(id int) error {
	return poop.Chain(loadUser(id))
}

func main() {
	err := handleRequest(42)
	plainErr := errors.New("something went wrong")

	textLogger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	jsonLogger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	fmt.Println("=== TextHandler ===")
	textLogger.Error("request failed", "error", err, poop.ChainAttr("chain", err))
	textLogger.Error("plain error", "error", plainErr, poop.ChainAttr("chain", plainErr))

	fmt.Println("\n=== JSONHandler ===")
	jsonLogger.Error("request failed", "error", err, poop.ChainAttr("chain", err))
	jsonLogger.Error("plain error", "error", plainErr, poop.ChainAttr("chain", plainErr))
}
