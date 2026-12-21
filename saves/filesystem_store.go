package saves

import (
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

type FileStore struct {
	dir string
}

const stateExtension = ".state.json.gz"

// NewFileStore opens the platform's per-user save directory for native frontends.
func NewFileStore() (*FileStore, error) {
	base, err := userDataDir()
	if err != nil {
		return nil, err
	}
	return &FileStore{dir: filepath.Join(base, "gomeboycolor", "saves")}, nil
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

func (s *FileStore) Open(game string) (io.ReadCloser, error) {
	return os.Open(filepath.Join(s.dir, game+".sav"))
}

func (s *FileStore) Create(game string) (io.WriteCloser, error) {
	return s.create(game + ".sav")
}

func (s *FileStore) LoadState(romHash string, decode func(io.Reader) error) error {
	file, err := os.Open(filepath.Join(s.dir, romHash+stateExtension))
	if err != nil {
		return err
	}
	defer file.Close()

	compressed, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer compressed.Close()
	return decode(compressed)
}

func (s *FileStore) SaveState(romHash string, encode func(io.Writer) error) error {
	file, err := s.create(romHash + stateExtension)
	if err != nil {
		return err
	}
	compressed := gzip.NewWriter(file)
	encodeErr := errors.Join(encode(compressed), compressed.Close())
	return file.finish(encodeErr)
}

func (s *FileStore) create(filename string) (*saveFile, error) {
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
	return s.finish(nil)
}

func (s *saveFile) finish(operationErr error) error {
	temp := s.file.Name()
	defer os.Remove(temp)
	if err := errors.Join(operationErr, s.writeErr, s.file.Close()); err != nil {
		return err
	}
	return os.Rename(temp, s.destination)
}
