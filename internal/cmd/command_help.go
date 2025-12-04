package cmd

import (
	"fmt"

	"github.com/Fry-Fr/gator_cli/internal/config"
)

func HelpCommand(s *config.State, args ...string) error {
	fmt.Println("Available commands:")
	for _, cmd := range commands {
		fmt.Printf(" %s: %s\n", cmd.name, cmd.description)
	}
	return nil
}
