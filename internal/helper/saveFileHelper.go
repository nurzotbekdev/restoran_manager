package helper

import (
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

func SaveImageBytes(data []byte, folder string) (string, error) {
	if err := os.MkdirAll(folder, os.ModePerm); err != nil {
		return "", err
	}

	filename := uuid.New().String() + ".jpg"
	path := filepath.Join(folder, filename)

	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", err
	}

	return path, nil
}

func RemoveFile(path string) {
	if path == "" {
		return
	}

	_ = os.Remove(path)
}
