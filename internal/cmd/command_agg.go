package cmd

import (
	"fmt"
	"time"

	"github.com/Fry-Fr/gator_cli/internal/config"
)

func AggCommand(s *config.State, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("please provide a feed time between requests to aggregate")
	}
	interval_req := args[0]
	interval, err := time.ParseDuration(interval_req)
	if err != nil {
		return fmt.Errorf("invalid duration format: %v", err)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for ; ; <-ticker.C {
		fmt.Printf("(every %s)Scraping feeds...", interval_req)
		if err := ScrapeFeedsCommand(s); err != nil {
			return fmt.Errorf("error scraping feeds: %v", err)
		}
		fmt.Println("Scraping completed.")
	}
}
