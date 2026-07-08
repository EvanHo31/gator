package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/EvanHo31/gator/internal/config"
	"github.com/EvanHo31/gator/internal/database"
	_ "github.com/lib/pq"
)

const helpMessage = `a command is required!
gator available commands:
  - login
  - register
  - reset
  - users
  - agg
  - addfeed
  - feeds
  - follow
  - following
  - unfollow
  - browse
`

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("error reading config file: %v\n", err)
	}
	db, err := sql.Open("postgres", cfg.Db_url)
	dbQueries := database.New(db)
	curState := initState(&cfg, dbQueries)
	cmds := initCommmands()
	args := os.Args
	if len(args) < 2 {
		fmt.Printf(helpMessage)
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
