package storage

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// LocalStore persists uploaded images on a local directory / mounted volume.
type LocalStore struct {
	rootDir string
}

func NewLocalStore(rootDir string) (*LocalStore, error) {
	for _, sub := range []string{"avatars", "proofs"} {
		if err := os.MkdirAll(filepath.Join(rootDir, sub), 0o755); err != nil {
			return nil, fmt.Errorf("create local storage dir %s: %w", sub, err)
		}
	}
	return &LocalStore{rootDir: rootDir}, nil
}

func (l *LocalStore) safePath(key string) (string, error) {
	cleaned := filepath.Clean(strings.TrimPrefix(key, "/"))
	if cleaned == "." || strings.HasPrefix(cleaned, "..") || strings.Contains(cleaned, "..") {
		return "", errors.New("invalid storage key")
	}
	return filepath.Join(l.rootDir, cleaned), nil
}

func (l *LocalStore) Put(_ context.Context, key, _ string, data []byte) error {
	full, err := l.safePath(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, data, 0o644)
}

func (l *LocalStore) Get(_ context.Context, key string) (*Object, error) {
	full, err := l.safePath(key)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(full)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	head := make([]byte, 512)
	n, _ := f.Read(head)
	_, _ = f.Seek(0, 0)
	return &Object{
		Body:        f,
		ContentType: http.DetectContentType(head[:n]),
		Size:        info.Size(),
	}, nil
}

func (l *LocalStore) Delete(_ context.Context, key string) error {
	full, err := l.safePath(key)
	if err != nil {
		return err
	}
	err = os.Remove(full)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
