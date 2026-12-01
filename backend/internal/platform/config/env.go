package config

import (
	"errors"
	"io/fs"
	"os"

	"github.com/joho/godotenv"
)

// LoadDotEnv fills unset process variables from the working directory's .env.
func LoadDotEnv() error {
	values, err := godotenv.Read(".env")
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		// Parse errors can contain raw lines from the file, including credentials.
		return errors.New("could not read .env (check file permissions and syntax)")
	}
	for name, value := range values {
		if _, exists := os.LookupEnv(name); exists {
			continue
		}
		if err := os.Setenv(name, value); err != nil {
			return errors.New("invalid environment entry in .env")
		}
	}
	return nil
}
