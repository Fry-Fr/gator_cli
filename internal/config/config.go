package config

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"

	"github.com/Fry-Fr/gator_cli/internal/database"
)

type State struct {
	Config *Config
	DB     *database.Queries
	User   *database.User
}

type Config struct {
	FilePath        string
	DatabaseURL     string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const ConfigFileName = ".gatorconfig.json"

func (c *Config) ReadConfig() (*Config, error) {
	hd, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("%v", err)
	}

	filepath := fmt.Sprintf("%s/%s", hd, ConfigFileName)
	c.FilePath = filepath

	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("%v", err)
	}

	if err := json.Unmarshal(data, c); err != nil {
		return nil, fmt.Errorf("%v", err)
	}

	return c, nil
}

func (c *Config) SetUser(user string) error {
	c.CurrentUserName = user

	updatedData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("%v", err)
	}

	filepath := c.FilePath
	if err := os.WriteFile(filepath, updatedData, 0644); err != nil {
		return err
	}

	return nil
}

func (c *Config) LogOut() error {
	c.CurrentUserName = ""
	updatedData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	filepath := c.FilePath
	if err := os.WriteFile(filepath, updatedData, 0644); err != nil {
		return fmt.Errorf("%v", err)
	}

	return nil
}

func ConnectDatabase(s *State) error {
	cfg := s.Config

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("%v", err)
	}

	s.DB = database.New(db)
	return nil
}
