package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type Config struct {
	Db_url            string `json:"db_url"`
	Current_user_name string `json:"current_user_name"`
	Current_user_id   uuid.UUID
}

const configFileName = ".gatorconfig.json"

func (c *Config) SetUser(username string, id uuid.UUID) error {
	c.Current_user_name = username
	c.Current_user_id = id
	err := write(*c)
	if err != nil {
		return fmt.Errorf("error writing %s: %v", configFileName, err)
	}
	return nil
}

func getFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(home, configFileName)
	return path, nil
}

func write(cfg Config) error {
	path, err := getFilePath()
	if err != nil {
		return err
	}
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	os.WriteFile(path, data, 0644)
	return nil
}

func Read() (Config, error) {
	path, err := getFilePath()
	if err != nil {
		return Config{}, err
	}
	buf, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	cfg := Config{}
	if err := json.Unmarshal(buf, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
