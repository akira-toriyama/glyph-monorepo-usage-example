package calendar

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

var now = time.Date(2026, time.December, 23, 9, 30, 0, 0, time.FixedZone("JST", 9*60*60))

func TestFormat(t *testing.T) {
	// The last day of a month, late in a zone where UTC is still on the day before.
	first := time.Date(2026, time.December, 31, 1, 0, 0, 0, time.FixedZone("JST", 9*60*60))
	got, err := Format([]string{"Oyakodon", "Rice, miso; soup"}, first, now)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.ReplaceAll(`BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//akira-toriyama//kondate//EN
BEGIN:VEVENT
UID:dinner-20261231@kondate
DTSTAMP:20261223T003000Z
DTSTART;VALUE=DATE:20261231
SUMMARY:Oyakodon
TRANSP:TRANSPARENT
END:VEVENT
BEGIN:VEVENT
UID:dinner-20270101@kondate
DTSTAMP:20261223T003000Z
DTSTART;VALUE=DATE:20270101
SUMMARY:Rice\, miso\; soup
TRANSP:TRANSPARENT
END:VEVENT
END:VCALENDAR
`, "\n", "\r\n")
	if got != want {
		t.Errorf("Format =\n%s\nwant\n%s", got, want)
	}
}

func TestFormatFoldsLongLines(t *testing.T) {
	for _, name := range []string{
		strings.Repeat("a", 67), // the longest summary that fits in one line
		strings.Repeat("a", 68),
		strings.Repeat("親子丼", 40),
		"x" + strings.Repeat("親子丼", 40),
	} {
		got, err := Format([]string{name}, now, now)
		if err != nil {
			t.Fatal(err)
		}
		for line := range strings.SplitSeq(got, "\r\n") {
			if len(line) > maxOctets || !utf8.ValidString(line) {
				t.Errorf("%q: line %q has %d octets, valid UTF-8: %t", name, line, len(line), utf8.ValidString(line))
			}
		}
		if unfolded := strings.ReplaceAll(got, "\r\n ", ""); !strings.Contains(unfolded, "SUMMARY:"+name+"\r\n") {
			t.Errorf("%q: unfolded, the file has no such summary:\n%s", name, unfolded)
		}
		if folds := strings.Count(got, "\r\n "); (folds == 0) != (len(name) <= 67) {
			t.Errorf("%q: %d folds", name, folds)
		}
	}
}

func TestFormatEscapesText(t *testing.T) {
	got, err := Format([]string{"a\\b\r\nc\nd\re"}, now, now)
	if err != nil {
		t.Fatal(err)
	}
	if want := "SUMMARY:a\\\\b\\nc\\nd\\ne\r\n"; !strings.Contains(got, want) {
		t.Errorf("Format =\n%q\nwant it to hold %q", got, want)
	}
}

func TestFormatRejectsNoDinners(t *testing.T) {
	if got, err := Format(nil, now, now); err == nil || got != "" {
		t.Errorf("Format = %q, %v; want no file and an error", got, err)
	}
}
