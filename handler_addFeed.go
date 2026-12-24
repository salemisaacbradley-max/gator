package main

import ("fmt"
		"context"
	"errors"
	"time"
	"github.com/google/uuid"
	"gator/internal/database")

func handlerAddFeed (s *state, cmd command) error {
	if len(cmd.Args) < 2 {
		return errors.New("Error Feed Name and/or URL Field was Blank\n")
	}
	user, err := s.db.GetUser(context.Background(), s.pointer.CurrentUsername)
	if err != nil {
		return fmt.Errorf("Error Adding Feed: %w\n", err)
	}
	//fmt.Println(user.Name)
	newFeed, err :=  s.db.CreateFeed(context.Background(), database.CreateFeed {
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(), //Remove this comment
		Name: cmd.Args[0],
		URL: cmd.Args[1],
		User_ID: user.id,
	})
	if err != nil {
		fmt.Errorf("Error Creating Feed %w\n", err)
	}
	fmt.Println(newFeed)
	if err != nil {
		return fmt.Errorf("Error Connecting Feed: %w\n", err)
	}
	return nil
}