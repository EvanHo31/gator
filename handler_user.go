package main

import (
	"context"
	"fmt"
	"time"

	"github.com/EvanHo31/gator/internal/database"
	"github.com/google/uuid"
)

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, user := range users {
		cur := ""
		if user.Name == s.cfg.Current_user_name {
			cur = "(current)"
		}
		fmt.Println("*", user.Name, cur)
	}
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("%s requires a username!", cmd.name)
	}
	username := cmd.args[0]
	args := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      username,
	}
	user, err := s.db.CreateUser(context.Background(), args)
	if err != nil {
		return err
	}
	s.cfg.SetUser(user.Name)
	fmt.Println("Created a new user")
	fmt.Printf("id: %v\ncreated_at: %v\nname: %s\n", user.ID, user.CreatedAt, user.Name)
	return nil
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("%s requires a username!", cmd.name)
	}
	username := cmd.args[0]
	user, err := s.db.GetUser(context.Background(), username)
	if err != nil {
		return err
	}
	if err := s.cfg.SetUser(user.Name); err != nil {
		return err
	}
	fmt.Println("set username to", s.cfg.Current_user_name)
	return nil
}

func middlewareLoggedIn(hdl func(s *state, cmd command, user database.User) error) func(s *state, cmd command) error {
	modfunc := func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.Current_user_name)
		if err != nil {
			return fmt.Errorf("user login is required\nerror: %w", err)
		}
		return hdl(s, cmd, user)
	}
	return modfunc
}
