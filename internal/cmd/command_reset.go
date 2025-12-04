package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/Fry-Fr/gator_cli/internal/config"
)

func ResetCommand(s *config.State, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.DB.ResetUsersTable(ctx); err != nil {
		return fmt.Errorf("reset users table error: %v", err)
	}
	fmt.Println("Users table reset successfully.")
	return nil
}
