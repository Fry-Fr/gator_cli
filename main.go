package main

import (
	"fmt"
	"os"

	"github.com/Fry-Fr/gator_cli/internal/cmd"
	"github.com/Fry-Fr/gator_cli/internal/config"

	_ "github.com/lib/pq"
)

func main() {
	state := &config.State{}
	state.Config = &config.Config{}
	_, err := state.Config.ReadConfig()
	if err != nil {
		fmt.Println("Error reading config:", err)
		os.Exit(1)
	}

	if err := config.ConnectDatabase(state); err != nil {
		fmt.Println("Error connecting database:", err)
		os.Exit(1)
	}

	if err := cmd.RunCommand(state); err != nil {
		fmt.Println("Error running command:", err)
		os.Exit(1)
	}
}
