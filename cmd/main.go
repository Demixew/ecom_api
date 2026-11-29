package main

import (
	"log/slog"
	"os"
)

func main() {
	cfg := config{
		addr: ":3000",
		db:   dbConfig{},
	}

	api := api{
		config: cfg,
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	h := api.mount()
	if err := api.run(h); err != nil {
		slog.Error("Server is unable to start", "error", err)
	}

}
