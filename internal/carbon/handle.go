package carbon

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

type Handle interface {
	io.Writer
	Close() error
}

type Opener interface {
	Open(string) (Handle, error)
}

type FileOpener struct {
	directory string
}

func NewFileOpener(directory string) (*FileOpener, error) {
	if directory == "" {
		return nil, errors.New("carbon directory is empty")
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return nil, err
	}
	return &FileOpener{directory: directory}, nil
}

type trackedFile struct {
	file *os.File
	once sync.Once
}

func (f *trackedFile) Write(payload []byte) (int, error) {
	return f.file.Write(payload)
}

func (f *trackedFile) Close() error {
	var err error
	f.once.Do(func() {
		err = f.file.Close()
	})
	return err
}

func (o *FileOpener) Open(hopper string) (Handle, error) {
	if hopper == "" {
		return nil, errors.New("hopper id is empty")
	}
	path := filepath.Join(o.directory, fmt.Sprintf("%s-dose.log", hopper))
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	return &trackedFile{file: file}, nil
}
