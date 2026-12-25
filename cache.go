package quill

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

// cachedFile returns where the cache keeps the content at url. The name is a
// hash, so nothing in url can point outside the cache.
func cachedFile(url string) (string, error) {
	folder, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(folder, "quill", fmt.Sprintf("%x", sha256.Sum256([]byte(url)))), nil
}

// readCache returns the content at url, if the cache has it.
func readCache(url string) ([]byte, error) {
	file, err := cachedFile(url)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(file)
}

// writeCache keeps the content at url. The file gets its name when it is
// complete, so a quill that is stopped never leaves half a file to read.
func writeCache(url string, content []byte) error {
	file, err := cachedFile(url)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	incomplete, err := os.CreateTemp(filepath.Dir(file), "incomplete-")
	if err != nil {
		return err
	}
	_, err = incomplete.Write(content)
	if closeErr := incomplete.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(incomplete.Name(), file)
	}
	if err != nil {
		_ = os.Remove(incomplete.Name())
	}
	return err
}
