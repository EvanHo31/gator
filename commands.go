package main

import (
	"context"
	"fmt"
	"time"

	"github.com/EvanHo31/gator/internal/database"
	"github.com/google/uuid"
)

type command struct {
	name string
	args []string
}

type commands struct {
	handlers map[string]func(*state, command) error
}

func initCommmands() commands {
	c := commands{
		handlers: map[string]func(*state, command) error{},
	}
	c.register("login", handlerLogin)
	c.register("register", handlerRegister)
	c.register("reset", handlerReset)
	c.register("users", handlerUsers)
	c.register("agg", handlerAgg)
	c.register("addfeed", handlerAddFeed)
	c.register("feeds", handlerFeeds)
	return c
}

func (c *commands) run(s *state, cmd command) error {
	hdl, ok := c.handlers[cmd.name]
	if !ok {
		return fmt.Errorf("[%s] handler for not found", cmd.name)
	}
	if err := hdl(s, cmd); err != nil {
		return err
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.handlers[name] = f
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
	if err := s.cfg.SetUser(user.Name, user.ID); err != nil {
		return err
	}
	fmt.Println("set username to", s.cfg.Current_user_name)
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
	s.cfg.SetUser(user.Name, user.ID)
	fmt.Println("Created a new user")
	fmt.Printf("id: %v\ncreated_at: %v\nname: %s\n", user.ID, user.CreatedAt, user.Name)
	return nil
}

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

func handlerReset(s *state, cmd command) error {
	return s.db.Reset(context.Background())
}

func handlerAgg(s *state, cmd command) error {
	// if len(cmd.args) == 0 {
	// 	return fmt.Errorf("%s requires an url", cmd.name)
	// }
	// // url := cmd.args[0]
	url := "https://www.wagslane.dev/index.xml"
	feed, err := fetchFeed(context.Background(), url)
	if err != nil {
		return fmt.Errorf("Unable to fetch from %s\nerror: %v", url, err)
	}
	fmt.Printf("---RSSFeed---\n%v\n", *feed)
	return nil
}

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("%s requires 2 arguments: name, url", cmd.name)
	}
	if s.cfg.Current_user_id == uuid.Nil {
		return fmt.Errorf("user login is required\n")
	}
	fmt.Printf("current user: %s", s.cfg.Current_user_name)
	arg := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    s.cfg.Current_user_id,
	}
	feed, err := s.db.CreateFeed(context.Background(), arg)
	if err != nil {
		return err
	}
	fmt.Printf("Feed added!\nid: %v\ncreated at: %v\nname: %v\nurl: %v\nuser: %v",
		feed.ID, feed.CreatedAt, feed.Name, feed.Url, feed.UserID)
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	for idx, item := range feeds {
		fmt.Printf("%d - %s\nurl: %v\nuser: %v\n\n", idx+1, item.Name, item.Url, item.Username.String)
	}
	return nil
}

func handlerFollow(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("%s requires an url", cmd.name)
	}
	url := cmd.args[0]
	feed, err := s.db.GetFeed(context.Background(), url)
	if err != nil {
		return fmt.Errorf("feed not found - %s\n%v\n", url, err)
	}
	if s.cfg.Current_user_id == uuid.Nil {
		return fmt.Errorf("user login is requried")
	}
	args := database.CreateFeedFollowsParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    s.cfg.Current_user_id,
		FeedID:    feed.ID,
	}
	res, err := s.db.CreateFeedFollows(context.Background(), args)
	if err != nil {
		return fmt.Errorf("unable to follow feed\nerror: %v", err)
	}
	fmt.Printf("Following feed: %s\nuser: %s\n", res.FeedName, res.UserName)
	return nil
}
