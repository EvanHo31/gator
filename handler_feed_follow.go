package main

import (
	"context"
	"fmt"
	"time"

	"github.com/EvanHo31/gator/internal/database"
	"github.com/google/uuid"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("%s requires an url", cmd.name)
	}
	url := cmd.args[0]
	feed, err := s.db.GetFeed(context.Background(), url)
	if err != nil {
		return fmt.Errorf("feed not found - %s\n%v\n", url, err)
	}
	args := database.CreateFeedFollowsParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}
	res, err := s.db.CreateFeedFollows(context.Background(), args)
	if err != nil {
		return fmt.Errorf("unable to follow feed\nerror: %v", err)
	}
	fmt.Printf("Following feed: %s\nuser: %s\n", res.FeedName, res.UserName)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.Name)
	if err != nil {
		return err
	}
	fmt.Printf("%s is following feed(s):\n", user.Name)
	for idx, feed := range feeds {
		fmt.Printf("%d - %s\n", idx, feed.FeedName)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("%s requires an url", cmd.name)
	}
	feed, err := s.db.GetFeed(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("feed not found: %w", err)
	}
	args := database.DeleteFeedFollowParams{
		FeedID: feed.ID,
		UserID: user.ID,
	}
	err = s.db.DeleteFeedFollow(context.Background(), args)
	if err == nil {
		fmt.Println("Unfollowed successfully!")
	}
	return err
}
