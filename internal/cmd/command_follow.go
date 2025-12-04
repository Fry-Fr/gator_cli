package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/Fry-Fr/gator_cli/internal/config"
	"github.com/Fry-Fr/gator_cli/internal/database"
)

func FollowFeedCommand(s *config.State, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("feed URL is required")
	}
	feedURL := args[0]
	user := s.User
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	feed, err := s.DB.GetFeedByURL(ctx, feedURL)
	if err != nil {
		return fmt.Errorf("failed to get feed: %v", err)
	}
	params := database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	followFeed, err := s.DB.CreateFeedFollow(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to follow feed: %v", err)
	}
	fmt.Printf("Successfully followed feed: %v\n", followFeed.Name)

	return nil
}
