package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/Fry-Fr/gator_cli/internal/config"
)

func ListFollowedFeedsCommand(s *config.State, args ...string) error {
	user := s.User
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	followedFeeds, err := s.DB.GetFeedFollowByUserId(ctx, user.ID)
	if err != nil {
		return err
	}
	fmt.Println("Followed Feeds:")
	for _, feedFollow := range followedFeeds {
		fmt.Printf("• %v\n", feedFollow.Name)
	}
	return nil
}
