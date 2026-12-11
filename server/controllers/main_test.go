package controllers

import (
	"os"
	"testing"
)

// Keep the generated JWT secret out of the source tree.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "hammond-test")
	if err != nil {
		panic(err)
	}
	os.Setenv("CONFIG", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
