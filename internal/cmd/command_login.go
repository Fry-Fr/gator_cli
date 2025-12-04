package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/Fry-Fr/gator_cli/internal/config"
)

func LoginCommand(s *config.State, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("username argument is required")
	}

	name := args[0]

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := s.DB.GetUser(ctx, name)
	if err != nil {
		return fmt.Errorf("%v is not registered: %v", name, err)
	}

	if err := s.Config.SetUser(name); err != nil {
		return fmt.Errorf("%v", err)
	}

	fmt.Printf("%s logged in.\n", name)
	return nil
}
