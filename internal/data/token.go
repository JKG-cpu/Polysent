package data

import (
	"os"
	"sync"
)

type TokenStore struct {
	mu     sync.RWMutex
	key    [32]byte
	cached string
}

func (t *TokenStore) Get() (string, error) {
	t.mu.RLock()

	if t.cached != "" {
		defer t.mu.RUnlock()
		return t.cached, nil
	}
	t.mu.RUnlock()

	path, err := tokenFilePath()
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", ErrNoToken
		}
		return "", err
	}

	text, err := decrypt(t.key, data)
	if err != nil {
		return "", err
	}

	token := string(text)

	t.mu.Lock()
	t.cached = token
	t.mu.Unlock()

	return token, nil
}

func (t *TokenStore) Set(token string) error {
	path, err := tokenFilePath()
	if err != nil {
		return err
	}

	text, err := encrypt(t.key, []byte(token))
	if err != nil {
		return err
	}

	err = atomicWrite(path, text, 0600)
	if err != nil {
		return err
	}

	t.mu.Lock()
	t.cached = token
	t.mu.Unlock()

	return nil
}

func (t *TokenStore) Clear() error {
	path, err := tokenFilePath()
	if err != nil {
		return err
	}

	err = os.Remove(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	t.mu.Lock()
	t.cached = ""
	t.mu.Unlock()

	return nil
}

func NewTokenStore() (*TokenStore, error) {
	path, err := keyFilePath()
	if err != nil {
		return nil, err
	}

	key, err := loadKey(path)
	if err != nil {
		return nil, err
	}

	return &TokenStore{key: key}, nil
}
