package core

import (
	"testing"
	"time"
)

// Given two different links with the same name and timestamp
// When taggedName is called for both
// Then each gets its own name containing its link ID
func TestTaggedNameDistinct(t *testing.T) {
	ts := time.Unix(1700000000, 0)
	a := taggedName("IMG_1.jpg", ts, "link1xxxxyyy")
	b := taggedName("IMG_1.jpg", ts, "link2xxxxyyy")
	if want := "20231114_221320_link1xxx_IMG_1.jpg"; a != want {
		t.Fatalf("got %q, want %q", a, want)
	}
	if a == b {
		t.Fatalf("expected distinct names, both %q", a)
	}
}

// Given a capture time expressed in a non-UTC zone
// When plainName is called
// Then the timestamp in the name is in UTC
func TestPlainNameUsesUTC(t *testing.T) {
	ts := time.Date(2023, 11, 15, 5, 13, 20, 0, time.FixedZone("ICT", 7*60*60))
	if got, want := plainName("IMG_1.jpg", ts), "20231114_221320_IMG_1.jpg"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// Given a decrypted name containing a path separator
// When sanitizeName runs
// Then the separator is replaced
func TestSanitizeNameSlash(t *testing.T) {
	if got := sanitizeName("a/b.jpg"); got != "a_b.jpg" {
		t.Fatalf("got %q, want a_b.jpg", got)
	}
}

// Given an empty decrypted name
// When sanitizeName runs
// Then a placeholder name is returned
func TestSanitizeNameEmpty(t *testing.T) {
	if got := sanitizeName(""); got != "unnamed" {
		t.Fatalf("got %q, want unnamed", got)
	}
}

// Given a name containing every character Windows forbids
// When sanitizeName runs
// Then each forbidden character is replaced
func TestSanitizeNameWindowsChars(t *testing.T) {
	if got := sanitizeName(`a\b:c*d?e"f<g>h|i.jpg`); got != "a_b_c_d_e_f_g_h_i.jpg" {
		t.Fatalf("got %q, want a_b_c_d_e_f_g_h_i.jpg", got)
	}
}

// Given a name containing a control character
// When sanitizeName runs
// Then the control character is replaced
func TestSanitizeNameControlChar(t *testing.T) {
	if got := sanitizeName("a\x01b.jpg"); got != "a_b.jpg" {
		t.Fatalf("got %q, want a_b.jpg", got)
	}
}

// Given a name with a trailing dot, which Windows strips silently
// When sanitizeName runs
// Then the trailing dot is removed
func TestSanitizeNameTrailingDot(t *testing.T) {
	if got := sanitizeName("photo."); got != "photo" {
		t.Fatalf("got %q, want photo", got)
	}
}

// Given a Windows reserved device name as the file stem
// When sanitizeName runs
// Then the name is prefixed so Windows accepts it
func TestSanitizeNameReserved(t *testing.T) {
	if got := sanitizeName("CON.jpg"); got != "_CON.jpg" {
		t.Fatalf("got %q, want _CON.jpg", got)
	}
}
