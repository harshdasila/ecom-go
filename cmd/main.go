package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()

	cfg := config{
		addr: ":8080",
		db: dbConfig{
			dsn: "host=localhost port=5432 user=postgres password=postgres dbname=ecommerce sslmode=disable",
		},
	}
	//Database
	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)

	log.Println("connected to database", "dsn", cfg.db.dsn)
	api := application{
		config: cfg,
		db:     conn,
	}
	handler := api.mount()
	if err := api.run(handler); err != nil {
		log.Printf("server failed to start error: %s", err)
		os.Exit(1)
	}
}
