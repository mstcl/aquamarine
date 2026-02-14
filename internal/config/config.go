// Package config handles parsing configuration
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Config struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	PasswordCmd string `json:"password_cmd"`
	Host        string `json:"host"`
}

func Parse(f string) (*Config, error) {
	file, err := os.Open(f)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	defer file.Close()

	decoder := json.NewDecoder(file)

	c := Config{}

	if err := decoder.Decode(&c); err != nil {
		return nil, err
	}

	if len(c.Username) == 0 {
		return nil, errors.New("[ERROR] 'username' must be provided")
	}

	if len(c.Host) == 0 {
		return nil, errors.New("[ERROR] 'host' must be provided")
	}

	if len(c.Password) == 0 && len(c.PasswordCmd) == 0 {
		return nil, errors.New("[ERROR] Either 'password' or 'password_cmd' must be provided")
	}

	if len(c.PasswordCmd) > 0 {
		p, err := c.parsePasswordCmd()
		if err != nil {
			return nil, err
		}

		c.Password = p
	}

	return &c, nil
}

func (c *Config) parsePasswordCmd() (string, error) {
	buf := new(bytes.Buffer)
	passwordCmd := strings.Split(c.PasswordCmd, " ")
	cmd := exec.Command(passwordCmd[0], passwordCmd[1:]...)
	cmd.Stdout = buf

	if err := cmd.Run(); err != nil {
		return "", err
	}

	return strings.TrimRight(buf.String(), "\n"), nil
}
