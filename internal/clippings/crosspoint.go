package clippings

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// crossPointHeaderRe matches:
//
//	"- Your Highlight on Page 49 | <chapter> | Added on <date>"
var crossPointHeaderRe = regexp.MustCompile(
	`^- Your (Highlight|Note|Bookmark) on Page (\S+) \| (.+) \| Added on (.+)$`)

const crossPointDateLayout = "Monday, January 2, 2006, 3:04 PM"

func parseCrossPointHeader(header string, loc *time.Location, c *Clipping) error {
	m := crossPointHeaderRe.FindStringSubmatch(header)
	if m == nil {
		return errNotThisDialect
	}
	// The chapter is free text, so a field added by a firmware update
	// (say, "| Location 10-12 |") would otherwise be absorbed into it.
	// A chapter containing " | " is therefore treated as drift, unless it
	// repeats the title, as it does for web articles ("Post | Site name").
	if strings.Contains(m[3], " | ") && collapseSpace(m[3]) != collapseSpace(c.Title) {
		return fmt.Errorf("unexpected extra field in crosspoint header %q", header)
	}
	c.Kind = parseKind(m[1])
	c.Page = m[2]
	c.Section = m[3]
	t, err := time.ParseInLocation(crossPointDateLayout, m[4], loc)
	if err != nil {
		return fmt.Errorf("unrecognized crosspoint date %q", m[4])
	}
	c.AddedAt = t
	return nil
}

// joinCrossPointHeader joins a CrossPoint header that wraps over several
// lines, which happens when the chapter comes from an HTML title containing
// line breaks. The header must be complete before the first empty line, which
// separates it from the body; the wrapped lines may contain only spaces, but
// are not empty. Any other entry is returned unchanged.
func joinCrossPointHeader(e rawEntry) rawEntry {
	for i := 1; i < len(e.lines) && e.lines[i] != ""; i++ {
		header := strings.Join(e.lines[1:i+1], " ")
		if i > 1 {
			header = collapseSpace(header)
		}
		if crossPointHeaderRe.MatchString(header) {
			e.lines = append([]string{e.lines[0], header}, e.lines[i+1:]...)
			return e
		}
	}
	return e
}

func collapseSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
