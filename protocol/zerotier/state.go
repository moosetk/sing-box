//go:build with_zerotier

package zerotier

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/sagernet/sing/service/filemanager"
)

type stateFS struct {
	ctx       context.Context
	directory string
}

func newStateFS(ctx context.Context, directory string) stateFS {
	return stateFS{ctx: ctx, directory: directory}
}

func (s stateFS) resolve(name string) (string, error) {
	if !fs.ValidPath(name) {
		return "", fs.ErrInvalid
	}
	path := filepath.Join(s.directory, filepath.FromSlash(name))
	relative, err := filepath.Rel(s.directory, path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
		return "", fs.ErrInvalid
	}
	return path, nil
}

func (s stateFS) Open(name string) (fs.File, error) {
	path, err := s.resolve(name)
	if err != nil {
		return nil, err
	}
	return filemanager.Open(s.ctx, path)
}

func (s stateFS) WriteFile(name string, data []byte, perm fs.FileMode) error {
	path, err := s.resolve(name)
	if err != nil {
		return err
	}
	if err = filemanager.MkdirAll(s.ctx, filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return filemanager.WriteFile(s.ctx, path, data, perm)
}

func (s stateFS) Remove(name string) error {
	path, err := s.resolve(name)
	if err != nil {
		return err
	}
	return filemanager.Remove(s.ctx, path)
}
