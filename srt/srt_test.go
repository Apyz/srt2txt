package srt

import (
	"strings"
	"testing"
	"unicode/utf8"
)

const sample = "1\r\n00:00:00,000 --> 00:00:00,840\r\n哈喽大家好\r\n\r\n" +
	"2\r\n00:00:00,840 --> 00:00:01,940\r\n我是东方小程\r\n\r\n"

func TestParseBasic(t *testing.T) {
	cues, skipped, err := Parse(strings.NewReader(sample), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(cues) != 2 || skipped != 0 {
		t.Fatalf("want 2 cues, 0 skipped; got %d, %d", len(cues), skipped)
	}
	if cues[0].Index != 1 || cues[0].Start != "00:00:00,000" || cues[0].End != "00:00:00,840" {
		t.Errorf("bad first cue: %+v", cues[0])
	}
	if cues[0].Text != "哈喽大家好" || cues[1].Text != "我是东方小程" {
		t.Errorf("bad text: %q / %q", cues[0].Text, cues[1].Text)
	}
}

func TestParseEdgeCases(t *testing.T) {
	in := "\ufeff3\n00:00:02.500-->00:00:04,000\n{\\an8}<i>Hello</i> &amp; <b>world</b>\nsecond<br>line\n\n" +
		"\n4\n00:00:05,000 --> 00:00:06,000\n   spaced   out   \n\n" +
		"junk block without timestamp\n\n"
	cues, skipped, err := Parse(strings.NewReader(in), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(cues) != 2 || skipped != 1 {
		t.Fatalf("want 2 cues, 1 skipped; got %d, %d", len(cues), skipped)
	}
	if cues[0].Text != "Hello & world second line" {
		t.Errorf("tag cleaning failed: %q", cues[0].Text)
	}
	if cues[0].Start != "00:00:02.500" {
		t.Errorf("dot separator not handled: %q", cues[0].Start)
	}
	if cues[1].Text != "spaced out" {
		t.Errorf("whitespace collapse failed: %q", cues[1].Text)
	}
}

func TestParseWithoutIndex(t *testing.T) {
	in := "00:00:01,000 --> 00:00:02,000\n没有序号\n"
	cues, _, err := Parse(strings.NewReader(in), true)
	if err != nil || len(cues) != 1 {
		t.Fatalf("err=%v cues=%d", err, len(cues))
	}
	if cues[0].Index != 0 || cues[0].Text != "没有序号" {
		t.Errorf("bad cue: %+v", cues[0])
	}
}

func TestEncodeModes(t *testing.T) {
	cues, _, _ := Parse(strings.NewReader(sample), true)
	cases := []struct {
		mode     string
		numbered bool
		want     string
	}{
		{"line", false, "哈喽大家好\n我是东方小程\n"},
		{"blank", false, "哈喽大家好\n\n我是东方小程\n"},
		{"join", false, "哈喽大家好我是东方小程\n"},
		{"line", true, "1. 哈喽大家好\n2. 我是东方小程\n"},
	}
	for _, c := range cases {
		got := EncodeCues(cues, c.mode, c.numbered)
		if got != c.want {
			t.Errorf("mode=%s numbered=%v: got %q want %q", c.mode, c.numbered, got, c.want)
		}
	}
}

func TestDecode(t *testing.T) {
	cases := []struct {
		name string
		raw  []byte
		want string
	}{
		{"utf8", []byte("中文"), "中文"},
		{"utf8-bom", append([]byte{0xEF, 0xBB, 0xBF}, []byte("中文")...), "中文"},
		{"gbk", []byte{0xD6, 0xD0, 0xCE, 0xC4}, "中文"},
		{"utf16le-bom", []byte{0xFF, 0xFE, 0x2D, 0x4E, 0x87, 0x65}, "中文"},
		{"utf16be-bom", []byte{0xFE, 0xFF, 0x4E, 0x2D, 0x65, 0x87}, "中文"},
	}
	for _, c := range cases {
		got := Decode(c.raw)
		if got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
		if !utf8.ValidString(got) {
			t.Errorf("%s: result is not valid UTF-8", c.name)
		}
	}
}

func TestWithBOM(t *testing.T) {
	b := WithBOM("abc")
	if len(b) != 6 || b[0] != 0xEF || b[1] != 0xBB || b[2] != 0xBF || string(b[3:]) != "abc" {
		t.Errorf("bad BOM output: %v", b)
	}
}

func TestEmptyInput(t *testing.T) {
	cues, skipped, err := Parse(strings.NewReader(""), true)
	if err != nil || len(cues) != 0 || skipped != 0 {
		t.Errorf("err=%v cues=%d skipped=%d", err, len(cues), skipped)
	}
	if EncodeCues(nil, "line", false) != "" {
		t.Error("empty cues should render empty string")
	}
}
