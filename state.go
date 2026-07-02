package main

import "github.com/EvanHo31/gator/internal/config"

type state struct {
	cfg *config.Config
}

func initState(cfg *config.Config) state {
	return state{
		cfg: cfg,
	}
}
