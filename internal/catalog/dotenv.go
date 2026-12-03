package catalog

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const maxProfileBytes = 64 * 1024

var envKeyPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// ParseEnv reads single-line KEY=VALUE assignments for profile metadata and
// runtime checks. Values remain data and are never expanded or evaluated.
func ParseEnv(raw []byte) (map[string]string, error) {
	if len(raw) > maxProfileBytes || !utf8.Valid(raw) || strings.ContainsRune(string(raw), '\x00') {
		return nil, errors.New("expected a UTF-8 environment file up to 64 KiB without NUL bytes")
	}

	env := make(map[string]string)
	content := strings.TrimPrefix(string(raw), "\ufeff")
	for i, line := range strings.Split(content, "\n") {
		line = strings.Trim(line, " \t\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !found || !envKeyPattern.MatchString(key) {
			return nil, fmt.Errorf("line %d: expected KEY=VALUE", i+1)
		}
		if _, exists := env[key]; exists {
			return nil, fmt.Errorf("line %d: duplicate key %s", i+1, key)
		}
		parsed, err := dotenvValue(value)
		if err != nil {
			return nil, fmt.Errorf("line %d, %s: %w", i+1, key, err)
		}
		env[key] = parsed
	}
	return env, nil
}

func dotenvValue(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if strings.HasPrefix(trimmed, "#") && (value[0] == ' ' || value[0] == '\t') {
		return "", nil
	}
	value = trimmed
	if value == "" {
		return "", nil
	}
	if quote := value[0]; quote == '\'' || quote == '"' {
		return quotedValue(value, quote)
	}
	for i := 1; i < len(value); i++ {
		if value[i] == '#' && (value[i-1] == ' ' || value[i-1] == '\t') {
			return strings.TrimRight(value[:i], " \t"), nil
		}
	}
	return value, nil
}

func quotedValue(value string, quote byte) (string, error) {
	var decoded strings.Builder
	for i := 1; i < len(value); i++ {
		ch := value[i]
		if ch == quote {
			tail := strings.TrimSpace(value[i+1:])
			if tail != "" && !strings.HasPrefix(tail, "#") {
				return "", errors.New("unexpected text after quoted value")
			}
			return decoded.String(), nil
		}
		if ch == '\\' && i+1 < len(value) && (value[i+1] == quote || (quote == '"' && value[i+1] == '\\')) {
			i++
			ch = value[i]
		}
		decoded.WriteByte(ch)
	}
	return "", errors.New("unterminated quoted value")
}
