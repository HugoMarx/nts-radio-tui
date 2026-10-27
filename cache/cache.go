package cache

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

const (
	cacheFilename = "channels.json"
	maxAge        = 24 * time.Hour
)

type Validator interface {
	Validate() error
}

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
		return []byte{}, err
	}

	return cacheFile, nil
}

func LoadCache[T Validator](fetch func() ([]byte, error)) (T, error) {
	var zero T

	cacheOutdated, err := IsCacheOutdated()
	if err != nil {
		log.Println(err)
	}

	if !cacheOutdated {
		if cached, _, err := load[T](Read); err == nil {
			return cached, nil
		}
	}

	fresh, freshData, fetchErr := load[T](fetch)
	if fetchErr == nil {
		if _, err := Write(freshData); err != nil {
			log.Println(err)
		}
		return fresh, nil
	}

	stale, _, cacheReadErr := load[T](Read)
	if cacheReadErr == nil {
		return stale, nil
	}

	return zero, fmt.Errorf("loadcache | fetch: %w, cache_read: %w", fetchErr, cacheReadErr)
}

func load[T Validator](source func() ([]byte, error)) (T, []byte, error) {
	var zero T

	data, err := source()
	if err != nil {
		return zero, nil, err
	}

	decoded, err := decode[T](data)
	if err != nil {
		return zero, nil, err
	}

	if err := decoded.Validate(); err != nil {
		return zero, nil, err
	}

	return decoded, data, nil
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
