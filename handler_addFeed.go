package main

import (fmt
		)

func handlerAddFeed (name string, url string) error {
	user, err := s.db.GetUser(context.Context, name)
	if err != nil {
		return fmt.Errorf("Error Adding Feed: %w\n", err)
	}
	fmt.Println(user.Name)
	place, err :=  s.db.GetFeed(context.Context, )
	if err != nil {
		return fmt.Errorf("Error Connecting Feed: %w\n", err)
	}
}