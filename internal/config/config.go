package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

const TodoPathKey = "todo_txt_path"

type Settings struct {
	values *viper.Viper
	path   string
}

// Load reads the settings for one invocation.
func Load() (*Settings, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("get home directory: %w", err)
	}

	path := filepath.Join(homeDir, ".config", "togodo", "config.toml")
	values := viper.New()
	values.SetConfigFile(path)
	values.SetDefault(TodoPathKey, "todo.txt")
	if err := values.ReadInConfig(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}
	return &Settings{values: values, path: path}, nil
}

func (s *Settings) TodoPath() string {
	return ExpandHome(s.values.GetString(TodoPathKey))
}

func (s *Settings) All() map[string]any {
	return s.values.AllSettings()
}

func (s *Settings) Get(key string) (any, bool) {
	return s.values.Get(key), s.values.IsSet(key)
}

func (s *Settings) SetTodoPath(path string) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	s.values.Set(TodoPathKey, path)
	if err := s.values.WriteConfigAs(s.path); err != nil {
		return fmt.Errorf("write config %q: %w", s.path, err)
	}
	return nil
}

// ExpandHome expands a leading ~/ in a path.
func ExpandHome(path string) string {
	if len(path) > 1 && path[0] == '~' && path[1] == '/' {
		homeDir, err := os.UserHomeDir()
		if err == nil {
			path = filepath.Join(homeDir, path[2:])
		}
	}

	return path
}
