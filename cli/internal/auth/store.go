package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/zalando/go-keyring"
	"golang.org/x/oauth2"
)

const (
	keyringService = "funnel-cli"
	keyringPrefix  = "oauth:"
)

type Credentials struct {
	ClientID string       `json:"client_id"`
	Token    oauth2.Token `json:"token"`
}

type Store struct {
	profile  string
	filePath string
	keyring  keyringBackend
}

type keyringBackend interface {
	Get(service, user string) (string, error)
	Set(service, user, password string) error
	Delete(service, user string) error
}

type systemKeyring struct{}

func (systemKeyring) Get(service, user string) (string, error) {
	return keyring.Get(service, user)
}

func (systemKeyring) Set(service, user, password string) error {
	return keyring.Set(service, user, password)
}

func (systemKeyring) Delete(service, user string) error {
	return keyring.Delete(service, user)
}

func NewStore(profile string) (*Store, error) {
	if !validProfile(profile) {
		return nil, fmt.Errorf("invalid profile %q: use letters, numbers, dots, underscores, or hyphens", profile)
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find home directory: %w", err)
	}
	return &Store{
		profile:  profile,
		filePath: filepath.Join(homeDir, ".config", "funnel", "profiles", profile, "credentials.json"),
		keyring:  systemKeyring{},
	}, nil
}

func (s *Store) Load() (*Credentials, error) {
	if value, err := s.backend().Get(keyringService, s.keyringUser()); err == nil {
		var credentials Credentials
		if err := json.Unmarshal([]byte(value), &credentials); err != nil {
			return nil, fmt.Errorf("decode keychain credentials: %w", err)
		}
		return &credentials, nil
	}
	// Read credentials written by the pre-profile implementation once for the
	// default profile. Save() always writes to the profile-specific location.
	if s.profile == "default" {
		if value, err := s.backend().Get(keyringService, "oauth"); err == nil {
			var credentials Credentials
			if err := json.Unmarshal([]byte(value), &credentials); err != nil {
				return nil, fmt.Errorf("decode legacy keychain credentials: %w", err)
			}
			return &credentials, nil
		}
	}

	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, os.ErrNotExist
		}
		return nil, fmt.Errorf("read credentials: %w", err)
	}
	var credentials Credentials
	if err := json.Unmarshal(data, &credentials); err != nil {
		return nil, fmt.Errorf("decode credentials: %w", err)
	}
	return &credentials, nil
}

func (s *Store) Save(credentials *Credentials) error {
	data, err := json.Marshal(credentials)
	if err != nil {
		return fmt.Errorf("encode credentials: %w", err)
	}
	if err := s.backend().Set(keyringService, s.keyringUser(), string(data)); err == nil {
		_ = os.Remove(s.filePath)
		return nil
	}

	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	if err := os.WriteFile(s.filePath, data, 0o600); err != nil {
		return fmt.Errorf("write credentials: %w", err)
	}
	return nil
}

func (s *Store) Delete() error {
	_ = s.backend().Delete(keyringService, s.keyringUser())
	if s.profile == "default" {
		_ = s.backend().Delete(keyringService, "oauth")
	}
	if err := os.Remove(s.filePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("delete credentials: %w", err)
	}
	return nil
}

func (s *Store) keyringUser() string {
	return keyringPrefix + s.profile
}

func validProfile(profile string) bool {
	if profile == "" {
		return false
	}
	for _, char := range profile {
		if (char < 'a' || char > 'z') && (char < 'A' || char > 'Z') &&
			(char < '0' || char > '9') && char != '.' && char != '_' && char != '-' {
			return false
		}
	}
	return true
}

func (s *Store) backend() keyringBackend {
	if s.keyring == nil {
		return systemKeyring{}
	}
	return s.keyring
}
