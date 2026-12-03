package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gkarolyi/togodo/internal/cli"
)

func TestNewRootCmd(t *testing.T) {
	presenter := cli.NewPresenter(io.Discard)

	rootCmd := NewRootCmd(presenter)

	if rootCmd == nil {
		t.Fatal("NewRootCmd() returned nil")
	}

	if rootCmd.Use != "togodo" {
		t.Errorf("Expected Use to be 'togodo', got '%s'", rootCmd.Use)
	}

	if rootCmd.RunE == nil {
		t.Error("Expected RunE function to be set")
	}
}

func TestFileFlagOverridesConfiguredPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	configDir := filepath.Join(home, ".config", "togodo")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configDir, "config.toml"), []byte("todo_txt_path = '~/.config'\n"), 0600); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	presenter := cli.NewPresenter(&out)
	add := NewRootCmd(presenter)
	add.SetArgs([]string{"add", "Buy milk", "--file", "~/alternate.txt"})
	if err := add.Execute(); err != nil {
		t.Fatal(err)
	}
	out.Reset()

	list := NewRootCmd(presenter)
	list.SetArgs([]string{"-f", filepath.Join(home, "alternate.txt"), "list"})
	if err := list.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Buy milk") {
		t.Fatalf("list output = %q, want Buy milk", out.String())
	}
	out.Reset()
	show := NewRootCmd(presenter)
	show.SetArgs([]string{"config", "todo_txt_path"})
	if err := show.Execute(); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "todo_txt_path = ~/.config\n" {
		t.Fatalf("configured path output = %q, want ~/.config", got)
	}
}

func TestConfigPersistsTodoPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	var out bytes.Buffer
	presenter := cli.NewPresenter(&out)
	set := NewRootCmd(presenter)
	set.SetArgs([]string{"config", "todo_txt_path", "~/chosen.txt"})
	if err := set.Execute(); err != nil {
		t.Fatal(err)
	}

	add := NewRootCmd(presenter)
	add.SetArgs([]string{"add", "Buy milk"})
	if err := add.Execute(); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(home, "chosen.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(content); got != "Buy milk\n" {
		t.Fatalf("configured todo file = %q, want Buy milk", got)
	}
}
