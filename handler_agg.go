package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/EvanHo31/gator/internal/database"
	"github.com/google/uuid"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("%s requires time_between_reqs i.e: 1s, 1m, 1h", cmd.name)
	}
	delta, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("Unable to set time_betwween reqs %s", cmd.args[0])
	}
	fmt.Printf("Collecting feeds every %v\n", delta)
	ticker := time.NewTicker(delta)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
	return nil
}

func scrapeFeeds(s *state) {
	nextFeed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		fmt.Println("Unable to get next feed to fetch")
		return
	}
	markParams := database.MarkFeedFetchedParams{
		ID:        nextFeed.ID,
		UpdatedAt: time.Now(),
	}
	nextFeed, err = s.db.MarkFeedFetched(context.Background(), markParams)
	if err != nil {
		fmt.Println("Failed to mark feed")
		return
	}
	feed, err := fetchFeed(context.Background(), nextFeed.Url)
	if err != nil {
		fmt.Printf("Failed to fecth feed - %s\nerror: %v\n", nextFeed.Url, err)
	}
	// feed.PrintTitles()
	savePost(s, feed, nextFeed.ID)
}

func savePost(s *state, feed *RSSFeed, feedID uuid.UUID) {
	for _, item := range feed.Channel.Item {
		pubdate, err := time.Parse(item.PubDate, item.PubDate)
		if err != nil {
			pubdate = time.Now()
		}
		args := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: convertNullString(item.Description),
			PublishedAt: pubdate,
			FeedID:      feedID,
		}
		_, err = s.db.CreatePost(context.Background(), args)
		if err != nil {
			fmt.Printf("unable to save post: %v\n", err)
		}
	}
	fmt.Println("Saved posts successfully!")
	return
}

func convertNullString(s string) sql.NullString {
	if len(s) == 0 {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{
		String: s,
		Valid:  true,
	}
}
