package saves

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBatterySaveCreatesDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "saves")
	store := &FileStore{dir: dir}
	file, err := store.Create("game")
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := io.WriteString(file, "battery")
	if err := errors.Join(writeErr, file.Close()); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "game.sav"))
	if err != nil || string(data) != "battery" {
		t.Fatalf("battery save = %q, %v", data, err)
	}
}

func TestFailedSnapshotWritePreservesPreviousState(t *testing.T) {
	dir := t.TempDir()
	store := &FileStore{dir: dir}
	if err := store.SaveState("rom", func(w io.Writer) error {
		_, err := io.WriteString(w, "previous state")
		return err
	}); err != nil {
		t.Fatal(err)
	}

	encodeErr := errors.New("snapshot failed")
	err := store.SaveState("rom", func(w io.Writer) error {
		_, err := io.WriteString(w, "partial state")
		return errors.Join(err, encodeErr)
	})
	if !errors.Is(err, encodeErr) {
		t.Fatalf("save error = %v, want %v", err, encodeErr)
	}

	var data []byte
	err = store.LoadState("rom", func(r io.Reader) error {
		var err error
		data, err = io.ReadAll(r)
		return err
	})
	if err != nil || string(data) != "previous state" {
		t.Fatalf("snapshot = %q, %v", data, err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 || files[0].Name() != "rom"+stateExtension {
		t.Fatalf("files after failed write = %v, %v", files, err)
	}
}
