package cache

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

const cacheFilename = "channels.json"

func getCachePath() (string, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		log.Println(err)
		return "", err
	}

	return filepath.Join(cacheDir, "nts-cli", cacheFilename), nil
}

func Write(data []byte) (int, error) {
	path, err := getCachePath()
	if err != nil {
		log.Println(err)
		return 0, err
	}

	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0o755); err != nil {
		log.Println(err)
		return 0, err
	}

	tmpFile, err := os.CreateTemp(dir, "channels*.json")
	if err != nil {
		log.Println(err)
		return 0, err
	}

	w, err := tmpFile.Write(data)
	if err != nil {
		log.Println(err)
		os.Remove(tmpFile.Name())
		return 0, err
	}

	if err = tmpFile.Close(); err != nil {
		log.Println(err)
		os.Remove(tmpFile.Name())
		return 0, err
	}

	if err = os.Rename(tmpFile.Name(), path); err != nil {
		log.Println(err)
		os.Remove(tmpFile.Name())
		return 0, err
	}

	return w, nil
}

func Read() ([]byte, error) {
	path, err := getCachePath()
	if err != nil {
		log.Println(err)
		return []byte{}, err
	}

	cacheFile, err := os.ReadFile(path)
	if err != nil {
		log.Println(err)
	}

	if errors.Is(err, fs.ErrNotExist) {
		log.Println("No cache.")
		return []byte{}, nil
	}

	if !json.Valid(cacheFile) {
		log.Println("Unreadable cache.")
		return []byte{}, nil
	}

	return cacheFile, nil
}
