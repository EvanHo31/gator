package main

import (
	"github.com/EvanHo31/gator/internal/config"
	"github.com/EvanHo31/gator/internal/database"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

func initState(cfg *config.Config, db *database.Queries) state {
	return state{
		db:  db,
		cfg: cfg,
	}
}
