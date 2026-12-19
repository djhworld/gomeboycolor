package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

type fileStore struct {
	dir string
}

const stateExtension = ".state.json.gz"

func newFileStore() (*fileStore, error) {
	base, err := userDataDir()
	if err != nil {
		return nil, err
	}
	return &fileStore{dir: filepath.Join(base, "gomeboycolor", "saves")}, nil
}

func userDataDir() (string, error) {
	if runtime.GOOS == "windows" {
		return os.UserConfigDir()
	}
	if runtime.GOOS != "darwin" {
		if dir := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dir) {
			return dir, nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "darwin" {
		return filepath.Join(home, "Library", "Application Support"), nil
	}
	return filepath.Join(home, ".local", "share"), nil
}

func (s *fileStore) Open(game string) (io.ReadCloser, error) {
	return os.Open(filepath.Join(s.dir, game+".sav"))
}

func (s *fileStore) Create(game string) (io.WriteCloser, error) {
	return s.create(game + ".sav")
}

func (s *fileStore) openState(romHash string) (*os.File, error) {
	return os.Open(filepath.Join(s.dir, romHash+stateExtension))
}

func (s *fileStore) createState(romHash string) (*saveFile, error) {
	return s.create(romHash + stateExtension)
}

func (s *fileStore) create(filename string) (*saveFile, error) {
	if err := os.MkdirAll(s.dir, 0700); err != nil {
		return nil, err
	}
	file, err := os.CreateTemp(s.dir, filename+"-*.tmp")
	if err != nil {
		return nil, err
	}
	return &saveFile{file: file, destination: filepath.Join(s.dir, filename)}, nil
}

type saveFile struct {
	file        *os.File
	destination string
	writeErr    error
}

func (s *saveFile) Write(data []byte) (int, error) {
	if s.writeErr != nil {
		return 0, s.writeErr
	}
	n, err := s.file.Write(data)
	s.writeErr = err
	return n, err
}

func (s *saveFile) Close() error {
	temp := s.file.Name()
	defer os.Remove(temp)
	if err := errors.Join(s.writeErr, s.file.Close()); err != nil {
		return err
	}
	return os.Rename(temp, s.destination)
}
