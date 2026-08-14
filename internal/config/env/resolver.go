package env

import (
	"fmt"
	"os"
)

func Resolve[T any](
	cliSet bool,
	cliValue T,
	envName string,
	parseEnv func(string) (T, error),
) (*T, error) {
	raw, exists := os.LookupEnv(envName)
	if exists {
		value, err := parseEnv(raw)
		if err != nil {
			var zero T
			return &zero, fmt.Errorf("parse %s=%q: %w", envName, raw, err)
		}
		return &value, nil
	}

	if cliSet {
		return &cliValue, nil
	}

	return &cliValue, nil
}
