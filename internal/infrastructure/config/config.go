package config

import (
	"os"
)

func EnsureXrayConfig(
	path string,
) error {

	if _, err := os.Stat(path); err == nil {
		return nil
	}

	return os.WriteFile(
		path,
		BaseConfig,
		0644,
	)
}
