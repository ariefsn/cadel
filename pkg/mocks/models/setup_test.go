package models

import (
	"os"
	"testing"

	"github.com/ariefsn/cadel/pkg/env"
)

func TestMain(m *testing.M) {
	os.Setenv("JWT_SECRET", "test-secret-key-for-unit-tests")
	os.Setenv("JWT_EXPIRY", "300")
	os.Setenv("RESET_PASSWORD_CODE_EXPIRY", "30")
	env.InitEnv()
	os.Exit(m.Run())
}
