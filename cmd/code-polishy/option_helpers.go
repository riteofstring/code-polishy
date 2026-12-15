package main

import (
	"fmt"
	"strings"
)

func namedOptionValue(arguments []string, option string) (string, int, bool, error) {
	argument := arguments[0]
	if argument == option {
		if len(arguments) < 2 || arguments[1] == "" || strings.HasPrefix(arguments[1], "--") {
			return "", 0, true, fmt.Errorf("%s requires a non-empty value", option)
		}
		return arguments[1], 2, true, nil
	}
	prefix := option + "="
	if !strings.HasPrefix(argument, prefix) {
		return "", 0, false, nil
	}
	value := strings.TrimPrefix(argument, prefix)
	if value == "" {
		return "", 0, true, fmt.Errorf("%s requires a non-empty value", option)
	}
	return value, 1, true, nil
}

func errorsDuplicateOption(command, option string) error {
	return fmt.Errorf("%s accepts %s only once", command, option)
}
