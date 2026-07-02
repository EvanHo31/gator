package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/EvanHo31/gator/internal/config"
	"github.com/EvanHo31/gator/internal/database"
	_ "github.com/lib/pq"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("error reading config file: %v\n", err)
	}
	db, err := sql.Open("postgres", cfg.Db_url)
	curState := initState(&cfg, db)
	dbQueries := database.New(db)
	cmds := initCommmands()
	cmds.register("login", handlerLogin)
	args := os.Args
	if len(args) <= 2 {
		fmt.Println("not enough input")
		os.Exit(1)
	}
	cmd := command{
		name: args[1],
		args: args[2:],
	}
	if err := cmds.run(&curState, cmd); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
