// Does:  Reads and updates the Discord credential in the user's home directory.
// Holds: The managed token takes precedence and updates preserve unrelated lines.
package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	startMarker = "# >>> ripcord token >>>"
	endMarker   = "# <<< ripcord token <<<"
)

func writeDiscordEnvFile(token string) (path string, err error) {
	if token == "" || strings.ContainsAny(token, "\r\n\t\"'\\$`") {
		return "", errors.New("invalid token")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir, err := os.OpenRoot(home)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, dir.Close()) }()
	_, rest, err := readEnvFile(dir)
	if err != nil {
		return "", err
	}
	err = replaceFile(dir, discordEnvFile, func(w io.Writer) error {
		if rest != "" && !strings.HasSuffix(rest, "\n") {
			rest += "\n"
		}
		_, err := fmt.Fprintf(w, "%s%s\nexport DISCORD_TOKEN=%q\n%s\n", rest, startMarker, token, endMarker)
		return err
	})
	return filepath.Join(home, discordEnvFile), err
}

func readTokenFromEnvFile() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir, err := os.OpenRoot(home)
	if err != nil {
		return "", err
	}
	token, _, err := readEnvFile(dir)
	return token, errors.Join(err, dir.Close())
}

func readEnvFile(dir *os.Root) (token, unrelated string, err error) {
	if err := checkDestination(dir, discordEnvFile); err != nil {
		return "", "", err
	}
	data, err := dir.ReadFile(discordEnvFile)
	if errors.Is(err, fs.ErrNotExist) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	var rest strings.Builder
	var managed, legacy string
	var inBlock bool
	for line := range strings.Lines(string(data)) {
		trimmed := strings.TrimSpace(line)
		switch trimmed {
		case startMarker:
			if inBlock {
				return "", "", errors.New("nested Discord token block")
			}
			inBlock = true
		case endMarker:
			if !inBlock {
				return "", "", errors.New("unexpected end of Discord token block")
			}
			inBlock = false
		default:
			key, value, ok := strings.Cut(strings.TrimPrefix(trimmed, "export "), "=")
			if !ok || strings.TrimSpace(key) != "DISCORD_TOKEN" {
				rest.WriteString(line)
				continue
			}
			value = strings.Trim(strings.TrimSpace(value), `"'`)
			if inBlock {
				managed = value
			} else if legacy == "" {
				legacy = value
			}
		}
	}
	if inBlock {
		return "", "", errors.New("unterminated Discord token block")
	}
	if managed != "" {
		return managed, rest.String(), nil
	}
	return legacy, rest.String(), nil
}
