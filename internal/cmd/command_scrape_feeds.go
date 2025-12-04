package cmd

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Fry-Fr/gator_cli/internal/config"
	"github.com/Fry-Fr/gator_cli/internal/database"
	"github.com/Fry-Fr/gator_cli/internal/http"
)

var errUniquePostConstraint = errors.New("pq: duplicate key value violates unique constraint \"posts_url_key\"")

func ScrapeFeedsCommand(s *config.State, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	feed, err := s.DB.GetNextFeedToFetch(ctx)
	if err != nil {
		return err
	}

	if err = s.DB.MarkFeedFetched(ctx, feed.ID); err != nil {
		return err
	}

	rssFeed, err := (&http.RSSFeed{}).FetchFeed(ctx, feed.Url)
	if err != nil {
		return err
	}

	for _, item := range rssFeed.Channel.Item {
		pubDate, err := time.Parse("Mon, 02 Jan 2006 15:04:05 -0700", item.PubDate)
		if err != nil {
			return err
		}
		params := database.CreatePostParams{
			FeedID:      feed.ID,
			Title:       item.Title,
			Url:         item.Link,
			Description: item.Description,
			PublishedAt: pubDate,
		}
		_, err = s.DB.CreatePost(ctx, params)
		if err != nil && !strings.Contains(err.Error(), errUniquePostConstraint.Error()) {
			return err
		}
	}
	return nil
}
