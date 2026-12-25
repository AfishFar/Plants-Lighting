package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"time"
)

type Output struct {
	On        bool       `json:"on"`
	Revision  uint64     `json:"revision"`
	ChangedAt *time.Time `json:"changedAt"`
}
type Schedule struct {
	Start    string `json:"start"`
	End      string `json:"end"`
	Revision uint64 `json:"revision"`
}
type Snapshot struct {
	Plant        Output    `json:"plant"`
	Room         Output    `json:"room"`
	Schedule     Schedule  `json:"schedule"`
	Override     bool      `json:"override"`
	ClockValid   bool      `json:"clockValid"`
	ClockWarning bool      `json:"clockWarning"`
	SafeMode     bool      `json:"safeMode"`
	LastContact  time.Time `json:"lastContact"`
}

var minute = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

func validPeriod(s Schedule) bool {
	return minute.MatchString(s.Start) && minute.MatchString(s.End) && s.Start < s.End
}
func readSnapshot(path string) (*Snapshot, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var s Snapshot
	if err = json.Unmarshal(b, &s); err != nil || !validPeriod(s.Schedule) || s.LastContact.IsZero() {
		return nil, errors.New("invalid saved snapshot")
	}
	return &s, nil
}

// Rename a synced private file in the same directory. The old pair remains
// intact if writing or syncing the replacement fails.
func saveSnapshot(path string, s *Snapshot) error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".snapshot-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err = f.Write(b); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(name, path); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		return nil
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
