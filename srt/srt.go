// Package srt provides a small, dependency-light SRT (SubRip) subtitle parser.
//
// It is deliberately tolerant of the variations seen in real-world files:
//   - UTF-8, UTF-8 BOM, UTF-16LE (BOM) and GBK encodings
//   - LF, CRLF or CR line endings
//   - blocks without a numeric index
//   - timestamp lines using either ',' or '.' as the millisecond separator
//   - multi-line subtitle text
//   - HTML/SSA styling tags and {\anX} position overrides
package srt

import (
	"bufio"
	"bytes"
	"fmt"
	"html"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Cue is one subtitle entry. Index is the original sequence number (0 when the
// source block had no index). Time codes are kept verbatim for reference.
type Cue struct {
	Index int
	Start string
	End   string
	Text  string // cleaned text; lines joined with a single space
	Lines []string
}

var (
	// 00:00:00,000 --> 00:00:00,840  (also accepts '.' and optional spaces)
	timestampLine = regexp.MustCompile(`(?i)^\s*(\d{1,3}:\d{2}:\d{2}[,.]\d{1,3})\s*-->\s*(\d{1,3}:\d{2}:\d{2}[,.]\d{1,3})`)
	tagRE         = regexp.MustCompile(`<[^>]*>`)
	anRE           = regexp.MustCompile(`\{\\[^}]*\}`)
	brRE           = regexp.MustCompile(`(?i)<br\s*/?>`)
	spaceRE        = regexp.MustCompile(`\s+`)
	numRE          = regexp.MustCompile(`^\d+$`)
)

// Parse reads an SRT stream and returns its cues plus the number of blocks
// that were skipped because they contained no recognizable timestamp.
func Parse(r io.Reader, stripTags bool) ([]Cue, int, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, 0, err
	}
	text := Decode(data)
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.TrimPrefix(text, "\ufeff")

	var cues []Cue
	skipped := 0
	for _, block := range splitBlocks(text) {
		cue, ok := parseBlock(block, stripTags)
		if !ok {
			skipped++
			continue
		}
		cues = append(cues, cue)
	}
	return cues, skipped, nil
}

// splitBlocks separates on blank lines while tolerating whitespace-only lines.
func splitBlocks(text string) []string {
	var blocks []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			blocks = append(blocks, strings.Join(cur, "\n"))
			cur = nil
		}
	}
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		cur = append(cur, line)
	}
	flush()
	return blocks
}

func parseBlock(block string, stripTags bool) (Cue, bool) {
	lines := strings.Split(block, "\n")
	cue := Cue{}

	// Locate the timestamp line; anything before it (usually the index) is metadata.
	tsIdx := -1
	for i, line := range lines {
		if m := timestampLine.FindStringSubmatch(line); m != nil {
			tsIdx = i
			cue.Start, cue.End = m[1], m[2]
			break
		}
	}
	if tsIdx < 0 {
		return Cue{}, false
	}

	if tsIdx > 0 && numRE.MatchString(strings.TrimSpace(lines[0])) {
		_, _ = fmt.Sscanf(strings.TrimSpace(lines[0]), "%d", &cue.Index)
	}

	for _, line := range lines[tsIdx+1:] {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if stripTags {
			line = cleanLine(line)
		}
		if line != "" {
			cue.Lines = append(cue.Lines, line)
		}
	}
	if len(cue.Lines) == 0 {
		return Cue{}, false
	}
	cue.Text = strings.Join(cue.Lines, " ")
	return cue, true
}

func cleanLine(s string) string {
	s = brRE.ReplaceAllString(s, " ")
	s = anRE.ReplaceAllString(s, "")
	s = tagRE.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = spaceRE.ReplaceAllString(s, " ")
	return strings.TrimFunc(s, unicode.IsSpace)
}

// EncodeCues renders cues into the final txt content.
//
// mode: "line" (one cue per line), "blank" (blank line between cues),
// "join" (all text merged into one paragraph), "number" (prefix with index).
func EncodeCues(cues []Cue, mode string, numbered bool) string {
	if len(cues) == 0 {
		return ""
	}
	var b strings.Builder
	switch mode {
	case "join":
		parts := make([]string, 0, len(cues))
		for _, c := range cues {
			parts = append(parts, c.Text)
		}
		b.WriteString(strings.Join(parts, ""))
		b.WriteString("\n")
	case "blank":
		for i, c := range cues {
			if i > 0 {
				b.WriteString("\n")
			}
			writeCue(&b, c, numbered, i)
		}
	default: // "line"
		for i, c := range cues {
			writeCue(&b, c, numbered, i)
		}
	}
	return b.String()
}

func writeCue(b *strings.Builder, c Cue, numbered bool, i int) {
	if numbered {
		idx := c.Index
		if idx == 0 {
			idx = i + 1
		}
		fmt.Fprintf(b, "%d. %s\n", idx, c.Text)
		return
	}
	b.WriteString(c.Text)
	b.WriteString("\n")
}

// Decode converts raw bytes to a UTF-8 string, auto-detecting the encoding.
// Detection order: UTF-16 BOM, UTF-8 BOM, valid UTF-8, then GBK fallback.
func Decode(data []byte) string {
	if len(data) >= 2 {
		switch {
		case data[0] == 0xFF && data[1] == 0xFE: // UTF-16LE
			return decodeUTF16LE(data[2:])
		case data[0] == 0xFE && data[1] == 0xFF: // UTF-16BE
			return decodeUTF16BE(data[2:])
		}
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF}) // UTF-8 BOM
	if utf8Valid(data) {
		return string(data)
	}
	return decodeGBK(data)
}

func utf8Valid(b []byte) bool { return utf8.Valid(b) }

// utf8BOM is prepended to the output so Windows Notepad shows Chinese correctly.
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// WithBOM prepends a UTF-8 BOM to content.
func WithBOM(s string) []byte {
	return append(append([]byte{}, utf8BOM...), []byte(s)...)
}
