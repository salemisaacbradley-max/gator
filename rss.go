package main

import ("fmt"
		"context"
		"net/http"
		"io"
		"html"
		"time"
		"encoding/xml")

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func FetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Error with fetching feed: %w", err)
	}
	request.Header.Set("User-Agent", "gator")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("Error with Doing: %w", err)
	}
	defer resp.Body.Close()
	
	bite, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Error Reading: %w", err)
	}
	newFeed := RSSFeed{}
	err = xml.Unmarshal(bite, &newFeed)
	if err != nil {
		return nil, fmt.Errorf("Error Unmarshalling: %w", err)
	}
	newFeed.Channel.Title = html.UnescapeString(newFeed.Channel.Title)
	newFeed.Channel.Description = html.UnescapeString(newFeed.Channel.Description)
	for i := range newFeed.Channel.Item {
		newFeed.Channel.Item[i].Title = html.UnescapeString(newFeed.Channel.Item[i].Title)
		newFeed.Channel.Item[i].Description = html.UnescapeString(newFeed.Channel.Item[i].Description)
		
	}
	return &newFeed, nil
}

