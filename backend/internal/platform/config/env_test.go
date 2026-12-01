package config

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestLoadDotEnvPreservesProcessEnvironment(t *testing.T) {
	t.Chdir(t.TempDir())
	const fileKey = "EMS_DOTENV_TEST_FILE_VALUE"
	const systemKey = "EMS_DOTENV_TEST_SYSTEM_VALUE"
	const emptyKey = "EMS_DOTENV_TEST_EMPTY_VALUE"

	t.Setenv(fileKey, "")
	if err := os.Unsetenv(fileKey); err != nil {
		t.Fatal(err)
	}
	processKey := systemKey
	if runtime.GOOS == "windows" {
		processKey = strings.ToLower(systemKey)
	}
	t.Setenv(processKey, "system")
	t.Setenv(emptyKey, "")

	data := fileKey + "='from file # literal'\n" + systemKey + "=local\n" + emptyKey + "=local\n"
	if err := os.WriteFile(".env", []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := LoadDotEnv(); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{fileKey: "from file # literal", systemKey: "system", emptyKey: ""} {
		if got, exists := os.LookupEnv(key); !exists || got != want {
			t.Errorf("lookup %s = %q, %t; want %q, true", key, got, exists, want)
		}
	}
}

func TestLoadDotEnvAllowsMissingFile(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := LoadDotEnv(); err != nil {
		t.Fatal(err)
	}
}

func TestLoadDotEnvRedactsMalformedFile(t *testing.T) {
	t.Chdir(t.TempDir())
	const rawValue = "synthetic-secret"
	if err := os.WriteFile(".env", []byte("EMS_DOTENV_TEST_TOKEN=\""+rawValue+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := LoadDotEnv()
	if err == nil || strings.Contains(err.Error(), rawValue) {
		t.Fatal("expected a configuration error without file contents")
	}
}
