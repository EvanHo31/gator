package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

func (r *RSSFeed) PrintTitles() {
	fmt.Printf("Channel-%s (%s)\n", r.Channel.Title, r.Channel.Link)
	for idx, item := range r.Channel.Item {
		fmt.Printf("  %d: %s - %s\n", idx+1, item.Title, item.PubDate)
	}
	fmt.Println("---------------")
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	feed := RSSFeed{}
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return &feed, err
	}
	req.Header.Set("User-Agent", "gator")
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return &feed, err
	}
	rawData, err := io.ReadAll(res.Body)
	err = xml.Unmarshal(rawData, &feed)
	if err == nil {
		decodeEscapedHTML(&feed)
	}
	return &feed, err
}

func decodeEscapedHTML(feed *RSSFeed) {
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	for _, item := range feed.Channel.Item {
		item.Description = html.UnescapeString(item.Description)
		item.Title = html.EscapeString(item.Title)
	}
}
