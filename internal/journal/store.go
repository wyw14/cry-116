package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type Store struct {
	mu       sync.Mutex
	dir      string
	sequence int64
}

func Open(dir string) (*Store, error) {
	if dir == "" {
		return nil, errors.New("journal directory is required")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	store := &Store{dir: dir}
	if err := store.loadCursor(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *Store) loadCursor() error {
	path := filepath.Join(s.dir, "events.jsonl")
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var event Event
		if json.Unmarshal(scanner.Bytes(), &event) == nil && event.Sequence > s.sequence {
			s.sequence = event.Sequence
		}
	}
	return scanner.Err()
}

func (s *Store) Directory() string {
	return s.dir
}
