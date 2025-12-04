package cmd

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/Fry-Fr/gator_cli/internal/config"
	"github.com/Fry-Fr/gator_cli/internal/database"
)

func BrowsePostsCommand(s *config.State, args ...string) error {
	var limit int32 = 2
	if len(args) > 0 {
		v, err := strconv.ParseInt(args[0], 10, 32) // base 10, 32-bit range
		if err != nil {
			return fmt.Errorf("invalid limit %q: %w", args[0], err)
		}
		if v > 0 {
			limit = int32(v)
		}
	}
	user := s.User
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	params := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	}
	posts, err := s.DB.GetPostsForUser(ctx, params)
	if err != nil {
		return fmt.Errorf("error retrieving posts: %v", err)
	}

	for _, post := range posts {
		fmt.Printf("Feed: %s\n", post.Name)
		fmt.Printf("Title: %s\nURL: %s\nPublished At: %s\n\n", post.Title, post.Url, post.PublishedAt.Format(time.RFC1123))
	}

	return nil
}
