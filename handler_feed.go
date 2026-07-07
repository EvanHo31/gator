package main

import (
	"context"
	"fmt"
	"time"

	"github.com/EvanHo31/gator/internal/database"
	"github.com/google/uuid"
)

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("%s requires 2 arguments: name, url", cmd.name)
	}
	if s.cfg.Current_user_id == uuid.Nil {
		return fmt.Errorf("user login is required\n")
	}
	fmt.Printf("current user: %s\n", s.cfg.Current_user_name)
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
	err = handlerFollow(s, command{
		name: "follow",
		args: []string{feed.Url},
	})
	if err != nil {
		return fmt.Errorf("unable to follow newly created feed\nerror: %v", err)
	}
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
