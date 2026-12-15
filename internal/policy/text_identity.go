package policy

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

func NormalizeFeatureAlias(value string) (string, error) {
	return normalizedTextIdentity(value, 256)
}

func NormalizeCapabilityQuery(value string) (string, error) {
	return normalizedTextIdentity(value, 1024)
}

func normalizedTextIdentity(value string, maximum int) (string, error) {
	if !utf8.ValidString(value) || len(value) > maximum {
		return "", fmt.Errorf("text identity must be UTF-8 text of at most %d bytes", maximum)
	}
	for _, character := range value {
		if (unicode.IsControl(character) || unicode.In(character, unicode.Cf)) && !unicode.IsSpace(character) {
			return "", fmt.Errorf("text identity contains an unsupported control character")
		}
	}
	identity := strings.Join(strings.Fields(cases.Fold().String(norm.NFKC.String(value))), " ")
	if identity == "" || len(identity) > maximum {
		return "", fmt.Errorf("normalized text identity must contain at most %d UTF-8 bytes", maximum)
	}
	return identity, nil
}
