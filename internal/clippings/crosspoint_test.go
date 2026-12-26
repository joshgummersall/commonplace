package clippings

import (
	"strings"
	"testing"
)

// testdata/crosspoint/clippings.txt is synthetic, in the format of a real
// CrossPoint export.
func TestParseCrossPoint(t *testing.T) {
	clips, warnings := parseFile(t, fixture("crosspoint", "clippings.txt"), CrossPoint)
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
	checkClips(t, clips, []want{
		{kind: Highlight, dialect: CrossPoint, title: "On Walking", author: "Henry David Thoreau", page: "49",
			section: "On Walking", addedAt: date(2026, 10, 24, 10, 19, 0), textPrefix: "I have met with but one or two"},
		{kind: Highlight, dialect: CrossPoint, title: "Self-Reliance", author: "Ralph Waldo Emerson", page: "9",
			section: "Self-Reliance", addedAt: date(2026, 10, 24, 11, 15, 0), textPrefix: "Trust thyself: every heart"},
	})
}

// CrossPoint is young firmware; header changes in a later release must
// produce warnings, not quietly misread entries.
func TestParseCrossPointDrift(t *testing.T) {
	const title = "Self-Reliance (Ralph Waldo Emerson)\n"
	tests := []struct {
		name   string
		header string
		want   string
	}{
		{"location added", "- Your Highlight on Page 9 | Self-Reliance | Location 10-12 | Added on Saturday, October 24, 2026, 11:15 AM", "unexpected extra field"},
		{"chapter dropped", "- Your Highlight on Page 9 | Added on Saturday, October 24, 2026, 11:15 AM", "unrecognized crosspoint header"},
		{"seconds added", "- Your Highlight on Page 9 | Self-Reliance | Added on Saturday, October 24, 2026, 11:15:30 AM", "unrecognized crosspoint date"},
		{"comma dropped", "- Your Highlight on Page 9 | Self-Reliance | Added on Saturday, October 24, 2026 11:15 AM", "unrecognized crosspoint date"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clips, warnings, err := parseString(t, CrossPoint, crossPointEntry, title+tt.header+"\n\nSome text.")
			if err != nil {
				t.Fatal(err)
			}
			if len(clips) != 1 || len(warnings) != 1 {
				t.Fatalf("got %d clips, warnings %v; want 1 clip, 1 warning", len(clips), warnings)
			}
			if !strings.Contains(warnings[0].Reason, tt.want) {
				t.Errorf("warning = %q, want it to mention %q", warnings[0].Reason, tt.want)
			}
		})
	}
}

// CrossPoint copies a web article's HTML title into the chapter without
// collapsing its whitespace, so the header can wrap over several lines.
const wrappedEntry = `The Shape of Rivers | Field Notes ()
- Your Highlight on Page 39 | The Shape of Rivers
` + "      \n         | \n" + `        Field Notes | Added on Wednesday, November 25, 2026, 09:08 PM

A river is never finished.

It only | Added on silt.`

func TestParseCrossPointWrappedHeader(t *testing.T) {
	const singleLine = `The Shape of Rivers | Field Notes ()
- Your Highlight on Page 39 | The Shape of Rivers | Field Notes | Added on Wednesday, November 25, 2026, 09:08 PM

A river is never finished.

It only | Added on silt.`
	const otherChapter = `Collected Essays (Ann Lee)
- Your Highlight on Page 39 | Part One:
    Rivers | Added on Wednesday, November 25, 2026, 09:08 PM

A river is never finished.

It only | Added on silt.`

	const text = "A river is never finished.\n\nIt only | Added on silt."
	tests := []struct {
		name, entry, title, author, section string
	}{
		{"wrapped title", wrappedEntry, "The Shape of Rivers | Field Notes", "", "The Shape of Rivers | Field Notes"},
		{"title on one line", singleLine, "The Shape of Rivers | Field Notes", "", "The Shape of Rivers | Field Notes"},
		{"wrapped chapter", otherChapter, "Collected Essays", "Ann Lee", "Part One: Rivers"},
	}
	for _, tt := range tests {
		for _, dialect := range []Dialect{CrossPoint, ""} { // "" detects from the first entry
			t.Run(tt.name+"/"+string(dialect), func(t *testing.T) {
				clips, warnings, err := parseString(t, dialect, tt.entry, crossPointEntry)
				if err != nil || len(warnings) != 0 || len(clips) != 2 {
					t.Fatalf("got %d clips, warnings %v, err %v; want 2 clips", len(clips), warnings, err)
				}
				checkClips(t, clips[:1], []want{{kind: Highlight, dialect: CrossPoint, title: tt.title, author: tt.author,
					page: "39", section: tt.section, addedAt: date(2026, 11, 25, 21, 8, 0), textPrefix: text, textLen: len(text)}})
			})
		}
	}
}

func TestParseCrossPointWrappedHeaderDrift(t *testing.T) {
	const title = "Self-Reliance (Ralph Waldo Emerson)\n"
	const added = " | Added on Saturday, October 24, 2026, 11:15 AM"
	tests := []struct {
		name  string
		entry string
		want  string
	}{
		// The body ends like a header, so joining past the blank line would
		// misread the entry.
		{"never completes", "- Your Highlight on Page 9 | Self-\n  Reliance\n\nSome text" + added + "\nMore text.", "unrecognized crosspoint header"},
		{"never completes, no body", "- Your Highlight on Page 9 | Self-\n  Reliance", "unrecognized crosspoint header"},
		{"location added", "- Your Highlight on Page 9 | Self-Reliance\n  | Location 10-12" + added + "\n\nSome text.", "unexpected extra field"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clips, warnings, err := parseString(t, CrossPoint, crossPointEntry, title+tt.entry)
			if err != nil {
				t.Fatal(err)
			}
			if len(clips) != 1 || len(warnings) != 1 {
				t.Fatalf("got %d clips, warnings %v; want 1 clip, 1 warning", len(clips), warnings)
			}
			if !strings.Contains(warnings[0].Reason, tt.want) {
				t.Errorf("warning = %q, want it to mention %q", warnings[0].Reason, tt.want)
			}
		})
	}
}
