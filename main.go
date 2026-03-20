package main

import (
	"log/slog"
	"os"

	"github.com/fabio-sv/ops-cli/cmd"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))

	slog.SetDefault(logger)

	cmd.Execute()
}
