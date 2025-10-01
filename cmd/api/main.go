package main

import (
	"log"

	"github.com/devchux/go-socials/internal/db"
	"github.com/devchux/go-socials/internal/env"
	"github.com/devchux/go-socials/internal/store"
)

func main() {
	cfg := config{
		addr: env.GetString("ADDR", ":8000"),
		db: dbConfig{
			addr: env.GetString("DB_ADDR", "localhost:5432"),
		},
	}

	database, err := db.New(cfg.db.addr, cfg.db.maxOpenConns, cfg.db.maxIdleConns, cfg.db.connMaxLifetime)
	if err != nil {
		log.Panic(err)
	}

	store := store.NewStorage(database)

	app := &application{
		config: cfg,
		store:  store,
	}

	mux := app.mount()

	log.Fatal(app.run(mux))
}
