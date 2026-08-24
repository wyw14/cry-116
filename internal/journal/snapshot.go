package journal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

func (s *Store) SaveSnapshot(partition, kind string, value any, cursor int64, now time.Time) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	snapshot := Snapshot{Partition: partition, Cursor: cursor, Kind: kind, CreatedAt: time.Now().UTC(), Payload: body}
	encoded, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Join(s.dir, "snapshots")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	temporary := filepath.Join(dir, partition+".tmp")
	final := filepath.Join(dir, partition+".json")
	if err := os.WriteFile(temporary, encoded, 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, final)
}
