package todotxtlib

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
)

// ErrFileChanged reports that the file changed since the store loaded it.
var ErrFileChanged = errors.New("todo file changed on disk; review the updated list and try again")

type fileSnapshot struct {
	info os.FileInfo
	data []byte
}

func readFileSnapshot(path string) (fileSnapshot, error) {
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return fileSnapshot{}, nil
	}
	if err != nil {
		return fileSnapshot{}, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return fileSnapshot{}, err
	}
	if !info.Mode().IsRegular() {
		return fileSnapshot{}, fmt.Errorf("todo file %q is not a regular file", path)
	}
	data, err := io.ReadAll(file)
	return fileSnapshot{info: info, data: data}, err
}

func (f fileSnapshot) sameContents(other fileSnapshot) bool {
	return (f.info == nil) == (other.info == nil) && bytes.Equal(f.data, other.data)
}

func (s *todoStore) saveFile() error {
	next := fileSnapshot{data: []byte(s.WriteToString())}
	err := writeTodoFile(s.path, s.todos, func(info os.FileInfo) error {
		current, err := readFileSnapshot(s.path)
		if err != nil {
			return err
		}
		if !s.file.sameContents(current) {
			return ErrFileChanged
		}
		next.info = info
		return nil
	})
	if err == nil {
		s.file = &next
	}
	return err
}

// FileUpdate is a todo file snapshot prepared for application on the caller's event loop.
type FileUpdate struct {
	before *fileSnapshot
	after  *fileSnapshot
	todos  []Todo
}

// FileCheck captures the store's current file version and returns a check that can run in the background.
// In-memory stores return nil.
func (s *Service) FileCheck() func() (FileUpdate, error) {
	return s.store.fileCheck()
}

func (s *todoStore) fileCheck() func() (FileUpdate, error) {
	path, before := s.path, s.file
	if before == nil {
		return nil
	}
	return func() (FileUpdate, error) {
		info, err := os.Stat(path)
		if err != nil && !os.IsNotExist(err) {
			return FileUpdate{}, err
		}
		if info == nil && before.info == nil ||
			info != nil && before.info != nil && os.SameFile(info, before.info) &&
				info.Size() == before.info.Size() && info.ModTime().Equal(before.info.ModTime()) {
			return FileUpdate{}, nil
		}
		after, err := readFileSnapshot(path)
		if err != nil {
			return FileUpdate{}, err
		}
		update := FileUpdate{before: before, after: &after}
		if !before.sameContents(after) {
			update.todos, err = ReadTodos(bytes.NewReader(after.data))
		}
		return update, err
	}
}

// ApplyFileUpdate refreshes the store if the check still corresponds to its current version.
func (s *Service) ApplyFileUpdate(update FileUpdate) bool {
	return s.store.applyFileUpdate(update)
}

func (s *todoStore) applyFileUpdate(update FileUpdate) bool {
	if update.after == nil || update.before != s.file {
		return false
	}
	s.file = update.after
	if update.before.sameContents(*update.after) {
		return false
	}
	s.todos = update.todos
	return true
}
