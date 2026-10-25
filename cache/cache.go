package cache

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"
)

const (
	cacheFilename = "channels.json"
	maxAge        = 24 * time.Hour
)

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
		return 0, err
	}

	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}

	tmpFile, err := os.CreateTemp(dir, "channels*.json")
	if err != nil {
		return 0, err
	}

	w, err := tmpFile.Write(data)
	if err != nil {
		os.Remove(tmpFile.Name())
		return 0, err
	}

	if err = tmpFile.Close(); err != nil {
		os.Remove(tmpFile.Name())
		return 0, err
	}

	if err = os.Rename(tmpFile.Name(), path); err != nil {
		os.Remove(tmpFile.Name())
		return 0, err
	}

	return w, nil
}

func Read() ([]byte, error) {
	path, err := getCachePath()
	if err != nil {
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

	return cacheFile, nil
}

func LoadCache[T any](fetch func() ([]byte, error)) (T, error) {
	var cachedData []byte
	var zero T
	var decoded T

	cacheOutdated, err := IsCacheOutdated()
	if err != nil {
		log.Println(err)
	}

	if !cacheOutdated {
		cachedData, err = Read()
		if err == nil {
			decoded, err = decode[T](cachedData)
			if err == nil {
				return decoded, nil
			}
		}
	}

	freshData, err := fetch()
	if err == nil {
		decoded, err = decode[T](freshData)
		if err == nil {
			if _, err = Write(freshData); err != nil {
				log.Println(err)
			}
			return decoded, nil
		}
	}

	cachedData, err = Read()
	if err == nil {
		decoded, err = decode[T](cachedData)
		if err == nil {
			return decoded, nil
		}
	}

	return zero, fmt.Errorf("loadcache : %w", err)
}

func decode[T any](data []byte) (T, error) {
	var decoded T
	if err := json.Unmarshal(data, &decoded); err != nil {
		var zero T
		return zero, fmt.Errorf("decode: %w", err)
	}

	return decoded, nil
}

func IsCacheOutdated() (bool, error) {
	path, err := getCachePath()
	if err != nil {
		return true, err
	}

	stat, err := os.Stat(path)
	if err != nil {
		return true, err
	}

	if time.Since(stat.ModTime()) > maxAge {
		return true, nil
	}

	return false, nil
}
