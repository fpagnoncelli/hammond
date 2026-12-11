package common

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadJWTSecretUsesCustomEnv(t *testing.T) {
	dir := t.TempDir()
	if got := string(loadJWTSecret("my-own-secret", dir)); got != "my-own-secret" {
		t.Fatalf("got %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, jwtSecretFile)); !os.IsNotExist(err) {
		t.Fatalf("secret file should not be created when JWT_SECRET is set")
	}
}

func TestLoadJWTSecretGeneratesAndPersists(t *testing.T) {
	for _, env := range []string{"", "  ", "somethingverystrong", "A super strong secret that needs to be changed"} {
		dir := t.TempDir()
		first := string(loadJWTSecret(env, dir))
		if len(first) != 64 {
			t.Fatalf("env %q: expected 64 hex chars, got %q", env, first)
		}
		if second := string(loadJWTSecret(env, dir)); second != first {
			t.Fatalf("env %q: secret not persisted: %q != %q", env, first, second)
		}
	}
}

func TestLoadJWTSecretDiffersPerInstall(t *testing.T) {
	if string(loadJWTSecret("", t.TempDir())) == string(loadJWTSecret("", t.TempDir())) {
		t.Fatal("two installs got the same secret")
	}
}
