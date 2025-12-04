package cmd

import (
	"context"
	"fmt"

	"github.com/Fry-Fr/gator_cli/internal/config"
	"github.com/Fry-Fr/gator_cli/internal/database"
)

func UnfollowFeedCommand(s *config.State, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("missing feed URL to unfollow")
	}
	feedURL := args[0]
	feed, err := s.DB.GetFeedByURL(context.Background(), feedURL)
	if err != nil {
		return fmt.Errorf("error retrieving feed: %v", err)
	}

	params := database.DeleteFeedFollowParams{
		UserID: s.User.ID,
		FeedID: feed.ID,
	}

	err = s.DB.DeleteFeedFollow(context.Background(), params)
	if err != nil {
		return fmt.Errorf("error unfollowing feed: %v", err)
	}

	fmt.Printf("Successfully unfollowed feed: %s\n", feedURL)
	return nil
}
