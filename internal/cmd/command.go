package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/Fry-Fr/gator_cli/internal/config"
)

var commands map[string]Command

func init() {
	commands = map[string]Command{
		"help": {
			name:        "help",
			description: "Displays commands",
			Callback:    HelpCommand,
		},
		"logout": {
			name:        "logout",
			description: "Logs out the current user",
			Callback:    LogoutCommand,
		},
		"login": {
			name:        "login",
			description: "Logs in a user",
			Callback:    LoginCommand,
		},
		"register": {
			name:        "register",
			description: "Registers a new user",
			Callback:    RegisterCommand,
		},
		"reset": {
			name:        "reset",
			description: "Resets users table",
			Callback:    ResetCommand,
		},
		"users": {
			name:        "users",
			description: "Lists all users",
			Callback:    ListUsersCommand,
		},
		"agg": {
			name:        "agg",
			description: "Runs the aggregator",
			Callback:    AggCommand,
		},
		"addfeed": {
			name:        "addfeed",
			description: "Adds a new feed",
			Callback:    AddFeedCommand,
		},
		"feeds": {
			name:        "feeds",
			description: "Lists all feeds",
			Callback:    ListFeedsCommand,
		},
		"follow": {
			name:        "follow",
			description: "Follows a feed",
			Callback:    FollowFeedCommand,
		},
		"following": {
			name:        "following",
			description: "Lists followed feeds",
			Callback:    ListFollowedFeedsCommand,
		},
		"unfollow": {
			name:        "unfollow",
			description: "Unfollows a feed",
			Callback:    UnfollowFeedCommand,
		},
		"scrapeFeeds": {
			name:        "scrapeFeeds",
			description: "Scrapes all feeds for new entries",
			Callback:    ScrapeFeedsCommand,
		},
		"browse": {
			name:        "browse",
			description: "Browse posts from followed feeds",
			Callback:    BrowsePostsCommand,
		},
	}
}

type Command struct {
	name        string
	description string
	Callback    func(state *config.State, args ...string) error
}

func getCommands() map[string]Command {
	return commands
}

func getOsArgs() (string, []string) {
	if len(os.Args) < 2 {
		fmt.Println("missing command.")
		os.Exit(1)
	}
	commandName := os.Args[1:][0]
	args := os.Args[1:][1:]

	return commandName, args
}

func RunCommand(s *config.State) error {
	name, args := getOsArgs()
	command, exists := getCommands()[name]
	if exists {
		if err := register(s, command, args); err != nil {
			return fmt.Errorf("%v", err)
		}
	} else {
		return fmt.Errorf("Command %v not found", name)
	}
	return nil
}

func register(s *config.State, cmd Command, args []string) error {
	m := map[string]func(func(s *config.State, cmd Command) error) func(*config.State, Command) error{
		"addfeed":   middlewareLoggedIn,
		"follow":    middlewareLoggedIn,
		"following": middlewareLoggedIn,
		"unfollow":  middlewareLoggedIn,
		"browse":    middlewareLoggedIn,
	}
	if middleware, ok := m[cmd.name]; ok {
		return middleware(func(s *config.State, cmd Command) error {
			return cmd.Callback(s, args...)
		})(s, cmd)
	}
	return cmd.Callback(s, args...)
}

func middlewareLoggedIn(handler func(s *config.State, cmd Command) error) func(*config.State, Command) error {
	return func(s *config.State, cmd Command) error {
		currentUserName := s.Config.CurrentUserName
		if currentUserName == "" {
			return fmt.Errorf("no user logged in. Please log in first")
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		user, err := s.DB.GetUser(ctx, currentUserName)
		if err != nil {
			return fmt.Errorf("error retrieving user: %v", err)
		}

		s.User = &user

		return handler(s, cmd)
	}
}
