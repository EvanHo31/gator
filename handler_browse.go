package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/EvanHo31/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := int32(2)
	if len(cmd.args) > 0 {
		num, err := strconv.ParseInt(cmd.args[0], 10, 0)
		limit = int32(num)
		if err != nil {
			return fmt.Errorf("invalid limit input")
		}
	}
	args := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	}
	posts, err := s.db.GetPostsForUser(context.Background(), args)
	if err != nil {
		return fmt.Errorf("unable to get  posts: %v", err)
	}
	fmt.Println("Browsing posts for user", user.Name)
	for idx, post := range posts {
		fmt.Printf("%d-%s\ndescription: %s\nlink-> %s\n\n", idx+1, post.Title, post.Description.String, post.Url)
	}
	return nil
}
