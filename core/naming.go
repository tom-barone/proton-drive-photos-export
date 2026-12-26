package core

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// The tilde after the UTC timestamp distinguishes these paths from older
// exports, which always used an underscore there.
func photoPath(dir, name string, ts time.Time, linkID string) string {
	prefix := fmt.Sprintf("%s~%x_", ts.UTC().Format("20060102_150405"), sha256.Sum256([]byte(linkID)))
	name = sanitizeName(name)
	return filepath.Join(dir, prefix+name)
}

var reservedName = regexp.MustCompile(`^(?i)(CON|PRN|AUX|NUL|COM[1-9]|LPT[1-9])(\.|$)`)

// sanitizeName makes a decrypted file name safe on every target OS,
// replacing characters Windows forbids and dodging its reserved names.
func sanitizeName(name string) string {
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '_'
		}
		return r
	}, name)
	name = strings.TrimRight(name, ". ")
	if name == "" {
		return "unnamed"
	}
	if reservedName.MatchString(name) {
		return "_" + name
	}
	return name
}
