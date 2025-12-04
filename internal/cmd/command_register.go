package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/Fry-Fr/gator_cli/internal/config"
)

func RegisterCommand(s *config.State, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("missing username argument")
	}
	name := args[0]

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := s.DB.GetUser(ctx, name)
	if err == nil {
		return fmt.Errorf("%v is already registered", name)
	}

	user, err := s.DB.CreateUser(ctx, name)
	if err != nil {
		return fmt.Errorf("error creating user: %v", err)
	}

	if err := s.Config.SetUser(user.Name); err != nil {
		return fmt.Errorf("%v", err)
	}
	fmt.Printf("%v registered successfully.\n", user.Name)
	return nil
}
