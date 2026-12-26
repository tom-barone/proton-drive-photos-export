package core

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Given the same link resolved twice in one run
// When photoPath is called both times
// Then it returns the same path, so re-checks stay deterministic
func TestPhotoPathDeterministic(t *testing.T) {
	ts := time.Unix(1700000000, 0)
	a := photoPath("out", "IMG_1.jpg", ts, "link1")
	b := photoPath("out", "IMG_1.jpg", ts, "link1")
	if a != b {
		t.Fatalf("paths differ: %q vs %q", a, b)
	}
}

// Given links with a shared ID prefix and names differing only in case
// When photoPath is called for both
// Then their paths differ even on case-insensitive filesystems
func TestPhotoPathCollision(t *testing.T) {
	ts := time.Unix(1700000000, 0)
	a := photoPath("out", "IMG_1.jpg", ts, "12345678A")
	b := photoPath("out", "img_1.JPG", ts, "12345678a")
	if strings.EqualFold(a, b) {
		t.Fatalf("expected distinct paths, both %q", a)
	}
}

// Given a capture time expressed in a non-UTC zone
// When photoPath is called
// Then the timestamp in the name is in UTC
func TestPhotoPathUsesUTC(t *testing.T) {
	ts := time.Date(2023, 11, 15, 5, 13, 20, 0, time.FixedZone("ICT", 7*60*60))
	got := photoPath("out", "IMG_1.jpg", ts, "link1")
	if want := filepath.Join("out", "20231114_221320~32c0ccb1ea8b5a1620d7ade45822fa3df4fb8e6625486ef3ac97665bbb1a80f3_IMG_1.jpg"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// Given an original name that exceeds the remaining filename budget
// When photoPath shortens it
// Then the complete ID and as much of the original name as fits are retained
func TestPhotoPathLongName(t *testing.T) {
	const prefix = "20231114_221320~32c0ccb1ea8b5a1620d7ade45822fa3df4fb8e6625486ef3ac97665bbb1a80f3_"
	const budget = 255 - len(prefix)
	for _, tc := range []struct{ label, name, want string }{
		{"unicode stem", strings.Repeat("📷", 80) + ".jpg", strings.Repeat("📷", (budget-4)/4) + ".jpg"},
		{"long extension", "a." + strings.Repeat("x", 300), "a." + strings.Repeat("x", budget-2)},
		{"trailing space after truncation", strings.Repeat("a", budget-1) + " b", strings.Repeat("a", budget-1)},
	} {
		t.Run(tc.label, func(t *testing.T) {
			got := photoPath("out", tc.name, time.Unix(1700000000, 0), "link1")
			if want := filepath.Join("out", prefix+tc.want); got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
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
