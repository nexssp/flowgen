package generator

import (
	"fmt"
	"strings"
	"unicode"
)

func CanonicalActionName(namespace, verb string) string {
	return namespace + "." + verb
}

func IsCanonicalActionName(name, namespace string) bool {
	parts := strings.Split(name, ".")
	return len(parts) == 2 && parts[0] == namespace && validSlug(parts[0]) && validSlug(parts[1])
}

func validSlug(value string) bool {
	if value == "" || value[0] < 'a' || value[0] > 'z' {
		return false
	}
	for i := 1; i < len(value); i++ {
		c := value[i]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' {
			return false
		}
		if c == '_' && (i == len(value)-1 || value[i+1] == '_') {
			return false
		}
	}
	return true
}

func ValidateNamespace(namespace string) error {
	if !validSlug(namespace) {
		return fmt.Errorf("namespace %q must be lowercase ASCII and start with a letter; use only letters, digits, and underscores", namespace)
	}
	return nil
}

func SnakeCase(name string) (string, error) {
	runes := []rune(name)
	var out strings.Builder
	out.Grow(len(name) + 4)
	for i, current := range runes {
		if !unicode.IsLetter(current) && !unicode.IsDigit(current) && current != '_' {
			return "", fmt.Errorf("function name %q cannot be converted to a canonical action verb", name)
		}
		if current == '_' {
			if out.Len() > 0 && !strings.HasSuffix(out.String(), "_") {
				out.WriteByte('_')
			}
			continue
		}
		if unicode.IsUpper(current) {
			if i > 0 && out.Len() > 0 && !strings.HasSuffix(out.String(), "_") {
				previous := runes[i-1]
				nextIsLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
				if unicode.IsLower(previous) || unicode.IsDigit(previous) || (unicode.IsUpper(previous) && nextIsLower) {
					out.WriteByte('_')
				}
			}
			out.WriteRune(unicode.ToLower(current))
		} else {
			out.WriteRune(current)
		}
	}
	result := strings.Trim(out.String(), "_")
	if !validSlug(result) {
		return "", fmt.Errorf("function name %q becomes non-canonical action verb %q", name, result)
	}
	return result, nil
}
