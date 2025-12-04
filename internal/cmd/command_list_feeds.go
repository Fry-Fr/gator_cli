package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/Fry-Fr/gator_cli/internal/config"
)

func ListFeedsCommand(s *config.State, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	feeds, err := s.DB.GetFeeds(ctx)
	if err != nil {
		return err
	}

	if len(feeds) == 0 {
		fmt.Println("No feeds found.")
		return nil
	}

	fmt.Println("Feeds:")
	for _, feed := range feeds {
		fmt.Printf("  * Name: %s\n    URL: %s\n    User: %s\n", feed.Name, feed.Url, feed.Name_2)
	}
	return nil
}
