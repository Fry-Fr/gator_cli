package cmd

import (
	"github.com/Fry-Fr/gator_cli/internal/config"
)

func LogoutCommand(s *config.State, args ...string) error {
	return s.Config.LogOut()
}
