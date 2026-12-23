package data

import (
	"errors"
	"os"
	"path/filepath"
)

// loadKey will try to load the key from the given path.
// If no key exists, one will be created
func loadKey(keyPath string) ([32]byte, error) {
	var key [32]byte

	data, err := os.ReadFile(keyPath)

	// File exists
	if err == nil {
		// Right file size?
		if len(data) != 32 {
			return key, errors.New("key file is corrupted: wrong size")
		}
		copy(key[:], data)
		return key, nil
	}

	if !os.IsNotExist(err) {
		return key, err
	}

	key, err = generateKey()
	if err != nil {
		return key, err
	}

	err = os.WriteFile(keyPath, key[:], 0600)
	if err != nil {
		return key, err
	}

	return key, nil
}

func configDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	dir := filepath.Join(base, APPNAME)

	err = os.MkdirAll(dir, 0700)
	if err != nil {
		return "", err
	}

	return dir, nil
}

func keyFilePath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, KEYFILENAME), nil
}

func tokenFilePath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, TOKENFILENAME), nil
}

func settingsFilePath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, SETTINGSFILENAME), nil
}

func atomicWrite(path string, data []byte, perm os.FileMode) error {
	tmpPath := path + ".tmp"

	err := os.WriteFile(tmpPath, data, perm)
	if err != nil {
		return err
	}

	return os.Rename(tmpPath, path)
}
