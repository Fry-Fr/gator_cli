package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/Fry-Fr/gator_cli/internal/config"
)

func ListUsersCommand(s *config.State, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	users, err := s.DB.GetUsers(ctx)
	if err != nil {
		return fmt.Errorf("list users error: %v", err)
	}
	for _, user := range users {
		if user.Name == s.Config.CurrentUserName {
			fmt.Printf("* %v (current)\n", user.Name)
		} else {
			fmt.Printf("* %v\n", user.Name)
		}
	}
	return nil
}
