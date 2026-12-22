// Package calendar writes a plan of dinners as an iCalendar file (RFC 5545),
// the format in which calendar programs exchange events.
package calendar

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// Format returns an iCalendar file that holds an all-day event for each of
// dinners. The first event is on the date of first, and each later one is on
// the day after the one before it. An event's summary is the name in dinners,
// and the event does not mark its day as busy. The UID of an event depends on
// its date alone. now is the time to record as the time the events were
// written.
//
// Format returns an error when dinners is empty, because an iCalendar file
// needs at least one event.
func Format(dinners []string, first, now time.Time) (string, error) {
	if len(dinners) == 0 {
		return "", errors.New("no dinners to write")
	}
	var b strings.Builder
	writeLine(&b, "BEGIN:VCALENDAR")
	writeLine(&b, "VERSION:2.0")
	writeLine(&b, "PRODID:-//akira-toriyama//kondate//EN")
	year, month, day := first.Date()
	for i, dinner := range dinners {
		// In UTC, so that no date is skipped by a change of the clocks.
		date := time.Date(year, month, day+i, 0, 0, 0, 0, time.UTC).Format("20060102")
		writeLine(&b, "BEGIN:VEVENT")
		writeLine(&b, fmt.Sprintf("UID:dinner-%s@kondate", date))
		writeLine(&b, "DTSTAMP:"+now.UTC().Format("20060102T150405Z"))
		writeLine(&b, "DTSTART;VALUE=DATE:"+date)
		writeLine(&b, "SUMMARY:"+escape.Replace(dinner))
		writeLine(&b, "TRANSP:TRANSPARENT")
		writeLine(&b, "END:VEVENT")
	}
	writeLine(&b, "END:VCALENDAR")
	return b.String(), nil
}

// escape writes a text value (RFC 5545, section 3.3.11).
var escape = strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\r\n", `\n`, "\n", `\n`, "\r", `\n`)

// maxOctets is the longest line that RFC 5545, section 3.1, allows, without
// its line break.
const maxOctets = 75

// writeLine writes line and its CRLF. It folds a line that is too long: the
// rest goes on the next line, after one space, and no character is split.
func writeLine(b *strings.Builder, line string) {
	room := maxOctets
	for len(line) > room {
		end := room
		for !utf8.RuneStart(line[end]) {
			end--
		}
		b.WriteString(line[:end] + "\r\n ")
		line = line[end:]
		room = maxOctets - 1
	}
	b.WriteString(line + "\r\n")
}
