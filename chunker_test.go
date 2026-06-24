package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = `# Guide

Intro paragraph.

## Install

Run the tool.

` + "```sh\n# not a heading\n```" + `

### Flags

- --max-chars

## Deep dive

` + "Long paragraph text. Long paragraph text. Long paragraph text. Long paragraph text." + `
`

func TestParseHeadings(t *testing.T) {
	cases := []struct {
		name  string
		level int
		text  string
	}{
		{name: "top", level: 1, text: "Guide"},
		{name: "second", level: 2, text: "Install"},
		{name: "third", level: 3, text: "Flags"},
		{name: "last", level: 2, text: "Deep dive"},
	}
	heads := parseHeadings(sample)
	if len(heads) != len(cases) {
		t.Fatalf("got %d headings, want %d", len(heads), len(cases))
	}
	for i, tc := range cases {
		if heads[i].Level != tc.level || heads[i].Text != tc.text {
			t.Errorf("%s: heading = (%d, %q), want (%d, %q)", tc.name, heads[i].Level, heads[i].Text, tc.level, tc.text)
		}
	}
}

func TestChunkFileOffsets(t *testing.T) {
	chunks, err := ChunkFile("guide.md", sample, 80)
	if err != nil {
		t.Fatalf("ChunkFile: %v", err)
	}
	if len(chunks) < 3 {
		t.Fatalf("expected several chunks, got %d", len(chunks))
	}
	for i, c := range chunks {
		if c.Index != i {
			t.Errorf("chunk %d has index %d", i, c.Index)
		}
		if got := sample[c.Start:c.End]; got != c.Text {
			t.Errorf("chunk %d text does not match its source range", i)
		}
		if c.Chars != len(c.Text) {
			t.Errorf("chunk %d chars = %d, want %d", i, c.Chars, len(c.Text))
		}
		if c.Chars > 80 {
			t.Errorf("chunk %d has %d chars, over budget", i, c.Chars)
		}
		if c.FirstLine < 1 || c.LastLine < c.FirstLine {
			t.Errorf("chunk %d has bad line range %d..%d", i, c.FirstLine, c.LastLine)
		}
	}
}

func TestChunkFileHeadingPath(t *testing.T) {
	chunks, err := ChunkFile("guide.md", sample, 400)
	if err != nil {
		t.Fatalf("ChunkFile: %v", err)
	}
	var flags *Chunk
	for i := range chunks {
		if strings.Contains(chunks[i].Text, "### Flags") {
			flags = &chunks[i]
		}
	}
	if flags == nil {
		t.Fatal("no chunk contains the Flags heading")
	}
	want := []string{"Guide", "Install", "Flags"}
	if len(flags.HeadingPath) != len(want) {
		t.Fatalf("heading path = %v, want %v", flags.HeadingPath, want)
	}
	for i, w := range want {
		if flags.HeadingPath[i] != w {
			t.Errorf("heading path[%d] = %q, want %q", i, flags.HeadingPath[i], w)
		}
	}
}

func TestChunkFileRejectsBadBudget(t *testing.T) {
	if _, err := ChunkFile("guide.md", sample, 0); err == nil {
		t.Fatal("expected an error for a zero budget")
	}
}

func TestRunWritesJSONL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(path, []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	if err := run([]string{"--max-chars", "60", "--quiet", dir}, &out, &errBuf); err != nil {
		t.Fatalf("run: %v (stderr %q)", err, errBuf.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) < 2 {
		t.Fatalf("expected multiple records, got %d", len(lines))
	}
	for _, line := range lines {
		var c Chunk
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			t.Fatalf("bad JSONL record: %v", err)
		}
		if c.Path != path {
			t.Errorf("record path = %q, want %q", c.Path, path)
		}
	}
}
