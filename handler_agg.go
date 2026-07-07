package main

import (
	"context"
	"fmt"
)

func handlerAgg(s *state, cmd command) error {
	url := "https://www.wagslane.dev/index.xml"
	feed, err := fetchFeed(context.Background(), url)
	if err != nil {
		return fmt.Errorf("Unable to fetch from %s\nerror: %v", url, err)
	}
	fmt.Printf("---RSSFeed---\n%v\n", *feed)
	return nil
}
