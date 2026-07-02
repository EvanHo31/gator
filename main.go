package main

import (
	"fmt"

	"github.com/EvanHo31/gator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("error reading config file: %v\n", err)
	}
	cfg.SetUser("evan")
	cfg, err = config.Read()
	if err != nil {
		fmt.Printf("error reading config file [2]: %v\n", err)
	} else {
		fmt.Printf("db_url: %s\ncurrent_user_name: %s\n", cfg.Db_url, cfg.Current_user_name)
	}

}
