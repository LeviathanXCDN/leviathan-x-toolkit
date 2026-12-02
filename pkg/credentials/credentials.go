package credentials

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/zalando/go-keyring"
)

type Provider string

const (
	Wordfence Provider = "wordfence"
	Leviathan Provider = "leviathan"

	keyringService       = "Leviathan X Toolkit"
	legacyKeyringService = "FenrirLVX"
)

type keyringBackend interface {
	Get(service, user string) (string, error)
	Set(service, user, password string) error
}

type systemKeyring struct{}

func (systemKeyring) Get(service, user string) (string, error) {
	return keyring.Get(service, user)
}

func (systemKeyring) Set(service, user, password string) error {
	return keyring.Set(service, user, password)
}

type manager struct {
	mu      sync.RWMutex
	backend keyringBackend
	session map[Provider]string
}

var defaultManager = newManager(systemKeyring{})

func newManager(backend keyringBackend) *manager {
	return &manager{
		backend: backend,
		session: make(map[Provider]string),
	}
}

func Get(provider Provider) (string, error) {
	return defaultManager.get(provider)
}

func Save(provider Provider, value string) (bool, error) {
	return defaultManager.save(provider, value)
}

func (m *manager) get(provider Provider) (string, error) {
	envNames, ok := environmentNames(provider)
	if !ok {
		return "", fmt.Errorf("unsupported credential provider %q", provider)
	}
	for _, name := range envNames {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value, nil
		}
	}

	m.mu.RLock()
	value, ok := m.session[provider]
	m.mu.RUnlock()
	if ok {
		return value, nil
	}

	value, err := m.backend.Get(keyringService, string(provider))
	if errors.Is(err, keyring.ErrNotFound) {
		value, err = m.backend.Get(legacyKeyringService, string(provider))
	}
	if errors.Is(err, keyring.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read OS credential store: %w", err)
	}
	return strings.TrimSpace(value), nil
}

func (m *manager) save(provider Provider, value string) (bool, error) {
	if _, ok := environmentNames(provider); !ok {
		return false, fmt.Errorf("unsupported credential provider %q", provider)
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return false, fmt.Errorf("API key cannot be empty")
	}

	err := m.backend.Set(keyringService, string(provider), value)
	m.mu.Lock()
	m.session[provider] = value
	m.mu.Unlock()
	if err != nil {
		return false, fmt.Errorf("OS credential store unavailable; key is available for this run only: %w", err)
	}
	return true, nil
}

func environmentNames(provider Provider) ([]string, bool) {
	switch provider {
	case Wordfence:
		return []string{"WORDFENCE_API_KEY", "WORDfence_API_KEY"}, true
	case Leviathan:
		return []string{"LEVIATHAN_API_KEY"}, true
	default:
		return nil, false
	}
}
