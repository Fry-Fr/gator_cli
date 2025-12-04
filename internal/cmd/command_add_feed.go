package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/Fry-Fr/gator_cli/internal/config"
	"github.com/Fry-Fr/gator_cli/internal/database"
)

func AddFeedCommand(s *config.State, args ...string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: addfeed <feed_name> <feed_url>")
	}
	name := args[0]
	url := args[1]

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	user := s.User

	params := database.CreateFeedParams{
		Name:   name,
		Url:    url,
		UserID: user.ID,
	}
	feed, err := s.DB.CreateFeed(ctx, params)
	if err != nil {
		return fmt.Errorf("error creating feed: %v", err)
	}

	fmt.Println("Feed added successfully:")

	paramsfollowfeed := database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	followFeed, err := s.DB.CreateFeedFollow(ctx, paramsfollowfeed)
	if err != nil {
		return fmt.Errorf("error following feed: %v", err)
	}

	fmt.Println("Now following the feed:")
	fmt.Println(followFeed.Name)
	return nil
}
