package cmd

import (
	"io"
	"testing"

	"github.com/gkarolyi/togodo/internal/cli"
	"github.com/gkarolyi/togodo/todotxtlib"
)

func TestNewRootCmd(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := todotxtlib.NewService(store)
	presenter := cli.NewPresenter(io.Discard)

	rootCmd := NewRootCmd(service, store, presenter)

	if rootCmd == nil {
		t.Fatal("NewRootCmd() returned nil")
	}

	if rootCmd.Use != "togodo" {
		t.Errorf("Expected Use to be 'togodo', got '%s'", rootCmd.Use)
	}

	if rootCmd.Run == nil {
		t.Error("Expected Run function to be set")
	}
}
