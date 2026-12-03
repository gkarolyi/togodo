package todotxtlib

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// WriteTodoFile overwrites path with todos in todo.txt format.
func WriteTodoFile(path string, todos []Todo) error {
	return writeTodoFile(path, todos, nil)
}

func writeTodoFile(path string, todos []Todo, beforeRename func(os.FileInfo) error) error {
	mode := os.FileMode(0600)
	info, err := os.Lstat(path)
	if err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			path, err = filepath.EvalSymlinks(path)
			if err != nil {
				return err
			}
			info, err = os.Stat(path)
			if err != nil {
				return err
			}
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("cannot overwrite non-regular todo file %q", path)
		}
		mode = info.Mode().Perm()
	} else if !os.IsNotExist(err) {
		return err
	}

	file, err := os.CreateTemp(filepath.Dir(path), ".todo-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := WriteTodos(file, todos); err != nil {
		file.Close()
		return err
	}
	if err := file.Chmod(mode); err != nil {
		file.Close()
		return err
	}
	info, err = file.Stat()
	if err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if beforeRename != nil {
		if err := beforeRename(info); err != nil {
			return err
		}
	}
	return os.Rename(file.Name(), path)
}

// WriteTodos writes todos to w in todo.txt format.
func WriteTodos(w io.Writer, todos []Todo) error {
	for _, todo := range todos {
		if _, err := fmt.Fprintln(w, todo.Text); err != nil {
			return err
		}
	}
	return nil
}
