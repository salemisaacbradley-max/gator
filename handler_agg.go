package main

import ("fmt"
		"context")

func handlerAgg(s *state, cmd command) error {
	feed, err := FetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return fmt.Errorf("Error Fetching Feed: %w", err)
	}
	fmt.Printf("%+v\n", *feed)
	return nil
}