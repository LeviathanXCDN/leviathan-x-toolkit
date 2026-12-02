package credentials

import (
	"errors"
	"testing"

	"github.com/zalando/go-keyring"
)

type fakeKeyring struct {
	values map[string]string
	err    error
}

func (k *fakeKeyring) Get(service, user string) (string, error) {
	if k.err != nil {
		return "", k.err
	}
	value, ok := k.values[service+"/"+user]
	if !ok {
		return "", keyring.ErrNotFound
	}
	return value, nil
}

func (k *fakeKeyring) Set(service, user, password string) error {
	if k.err != nil {
		return k.err
	}
	k.values[service+"/"+user] = password
	return nil
}

func TestSaveAndGetUsesOSCredentialStore(t *testing.T) {
	t.Setenv("WORDFENCE_API_KEY", "")
	store := &fakeKeyring{values: make(map[string]string)}
	manager := newManager(store)

	persisted, err := manager.save(Wordfence, "wf-test-key")
	if err != nil {
		t.Fatal(err)
	}
	if !persisted {
		t.Fatal("key was not reported as persisted")
	}
	got, err := manager.get(Wordfence)
	if err != nil {
		t.Fatal(err)
	}
	if got != "wf-test-key" {
		t.Fatalf("Get() = %q, want saved key", got)
	}
}

func TestKeyringFailureKeepsKeyForCurrentRun(t *testing.T) {
	t.Setenv("LEVIATHAN_API_KEY", "")
	store := &fakeKeyring{
		values: make(map[string]string),
		err:    errors.New("keychain unavailable"),
	}
	manager := newManager(store)

	persisted, err := manager.save(Leviathan, "lev-test-key")
	if persisted || err == nil {
		t.Fatalf("Save() = (%v, %v), want session-only warning", persisted, err)
	}
	got, getErr := manager.get(Leviathan)
	if getErr != nil {
		t.Fatal(getErr)
	}
	if got != "lev-test-key" {
		t.Fatalf("Get() = %q, want session key", got)
	}
}

func TestEnvironmentKeyTakesPrecedence(t *testing.T) {
	t.Setenv("LEVIATHAN_API_KEY", "environment-key")
	store := &fakeKeyring{values: map[string]string{
		keyringService + "/leviathan": "saved-key",
	}}
	manager := newManager(store)

	got, err := manager.get(Leviathan)
	if err != nil {
		t.Fatal(err)
	}
	if got != "environment-key" {
		t.Fatalf("Get() = %q, want environment key", got)
	}
}

func TestSaveRejectsEmptyOrUnknownCredentials(t *testing.T) {
	manager := newManager(&fakeKeyring{values: make(map[string]string)})
	for _, test := range []struct {
		provider Provider
		value    string
	}{
		{provider: Wordfence, value: "  "},
		{provider: "other", value: "secret"},
	} {
		if _, err := manager.save(test.provider, test.value); err == nil {
			t.Errorf("Save(%q) accepted invalid input", test.provider)
		}
	}
}

func TestReadKeySavedBeforeToolkitRename(t *testing.T) {
	t.Setenv("LEVIATHAN_API_KEY", "")
	account := "/" + string(Leviathan)
	store := &fakeKeyring{values: map[string]string{legacyKeyringService + account: "previous-key"}}
	manager := newManager(store)

	got, err := manager.get(Leviathan)
	if got != "previous-key" || err != nil {
		t.Fatalf("read previous key = (%q, %v)", got, err)
	}

	store.values[keyringService+account] = "toolkit-key"
	got, err = manager.get(Leviathan)
	if got != "toolkit-key" || err != nil {
		t.Fatalf("read toolkit key = (%q, %v)", got, err)
	}
}
