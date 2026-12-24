package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// LeaseState stores a verified lease and its scheduled renewal time.
// A zero LeaseState means there is no saved lease.
type LeaseState struct {
	Lease      Lease     `json:"lease"`
	Thumbprint string    `json:"instance_thumbprint"`
	RenewAt    time.Time `json:"renew_at"`
}

// StateStore persists one replica's lease. Use a separate store per replica.
type StateStore interface {
	Load(context.Context) (LeaseState, error)
	Save(context.Context, LeaseState) error
}

// FileStateStore atomically replaces a lease state file with mode 0600.
// Provision its parent directory for the workload before opening the client.
type FileStateStore struct{ Path string }

type stateFile struct {
	Version int         `json:"version"`
	State   *LeaseState `json:"state"`
}

func (s FileStateStore) Load(ctx context.Context) (LeaseState, error) {
	if err := ctx.Err(); err != nil {
		return LeaseState{}, err
	}
	if s.Path == "" {
		return LeaseState{}, ErrState
	}
	raw, err := readFile(s.Path, 16384)
	if errors.Is(err, os.ErrNotExist) {
		return LeaseState{}, nil
	}
	if err != nil {
		return LeaseState{}, err
	}
	var file stateFile
	if json.Unmarshal(raw, &file) != nil || file.Version != 1 || file.State == nil {
		return LeaseState{}, ErrState
	}
	return *file.State, nil
}

func (s FileStateStore) Save(ctx context.Context, state LeaseState) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.Path == "" {
		return ErrState
	}
	dir := filepath.Dir(s.Path)
	file, err := os.CreateTemp(dir, ".ukku-lease-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(stateFile{Version: 1, State: &state})
	if err == nil {
		err = file.Sync()
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), s.Path); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		return nil
	}
	parent, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer parent.Close()
	return parent.Sync()
}
