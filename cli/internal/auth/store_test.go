package auth

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/oauth2"
)

type unavailableKeyring struct{}

func (unavailableKeyring) Get(string, string) (string, error) {
	return "", errors.New("keyring unavailable")
}
func (unavailableKeyring) Set(string, string, string) error { return errors.New("keyring unavailable") }
func (unavailableKeyring) Delete(string, string) error      { return errors.New("keyring unavailable") }

func TestStoreFallsBackToRestrictedFile(t *testing.T) {
	store := &Store{
		profile:  "local",
		filePath: filepath.Join(t.TempDir(), "funnel", "credentials.json"),
		keyring:  unavailableKeyring{},
	}
	want := &Credentials{
		ClientID: "client-id",
		Token: oauth2.Token{
			AccessToken:  "access-token",
			RefreshToken: "refresh-token",
		},
	}

	if err := store.Save(want); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(store.filePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("credentials permissions = %o, want 600", got)
	}

	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.ClientID != want.ClientID || got.Token.RefreshToken != want.Token.RefreshToken {
		t.Fatalf("loaded credentials = %#v, want %#v", got, want)
	}
}

func TestProfileNamesAreValidated(t *testing.T) {
	for _, profile := range []string{"local", "production-2026", "default.profile"} {
		if !validProfile(profile) {
			t.Errorf("validProfile(%q) = false", profile)
		}
	}
	for _, profile := range []string{"", "local/profile", "local profile"} {
		if validProfile(profile) {
			t.Errorf("validProfile(%q) = true", profile)
		}
	}
}
