package storage

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type LocalStorage struct {
	root    string
	baseURL string
}

func NewLocalStorage(root, baseURL string) (*LocalStorage, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &LocalStorage{root: root, baseURL: strings.TrimRight(baseURL, "/")}, nil
}

func (s *LocalStorage) Save(category string, entityID int, file io.Reader, filename string) (string, error) {
	ext := filepath.Ext(filename)
	if ext == "" {
		ext = ".bin"
	}
	safeName := fmt.Sprintf("%d_%d%s", entityID, time.Now().UnixNano(), ext)
	dir := filepath.Join(s.root, category, fmt.Sprintf("%d", entityID))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, safeName)
	out, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%s/%s/%d/%s", s.baseURL, category, entityID, safeName), nil
}

func (s *LocalStorage) Handler() http.Handler {
	return http.StripPrefix("/uploads/", http.FileServer(http.Dir(s.root)))
}

func DetectContentType(filename string, header []byte) string {
	if ct := mime.TypeByExtension(filepath.Ext(filename)); ct != "" {
		return ct
	}
	return http.DetectContentType(header)
}

func IsAllowedImage(contentType string) bool {
	return strings.HasPrefix(contentType, "image/")
}
