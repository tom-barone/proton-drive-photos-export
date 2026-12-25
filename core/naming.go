package core

import (
	"regexp"
	"strings"
	"time"
)

// plainName returns the usual file name for a photo. The timestamp is in
// UTC so the name does not depend on the computer's time zone.
func plainName(name string, ts time.Time) string {
	return ts.UTC().Format("20060102_150405") + "_" + sanitizeName(name)
}

// taggedName returns a file name that includes the start of the link ID,
// so it can only belong to that photo.
func taggedName(name string, ts time.Time, linkID string) string {
	return ts.UTC().Format("20060102_150405") + "_" + linkID[:min(8, len(linkID))] + "_" + sanitizeName(name)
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
