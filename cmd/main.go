package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/demixew/ecom_api/internal/env"
	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()

	cfg := config{
		addr: ":3000",
		db:   dbConfig{dsn: env.GetString("GOOSE_DBSTRING", "host=localhost user=postgres password=postgres dbname=ecom sslmode=disable")},
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)

	logger.Info("connected to database", "dsn", cfg.db.dsn)

	api := api{
		config: cfg,
		db:     conn,
	}

	h := api.mount()
	if err := api.run(h); err != nil {
		slog.Error("Server is unable to start", "error", err)
	}

}
