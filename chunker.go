package main

import (
	"errors"
	"strings"
)

// ErrMaxChars reports a non-positive chunk budget.
var ErrMaxChars = errors.New("max-chars must be positive")

// Heading is an ATX heading found in a Markdown document.
type Heading struct {
	Level int
	Text  string
	Start int
	Line  int
}

// Chunk is one JSONL record: a byte range of a Markdown file plus context.
type Chunk struct {
	Path        string   `json:"path"`
	Index       int      `json:"index"`
	HeadingPath []string `json:"heading_path"`
	Level       int      `json:"level"`
	Start       int      `json:"start"`
	End         int      `json:"end"`
	FirstLine   int      `json:"first_line"`
	LastLine    int      `json:"last_line"`
	Chars       int      `json:"chars"`
	Text        string   `json:"text"`
}

type section struct {
	start int
	end   int
	path  []string
	level int
	line  int
}

// lineOffsets returns the byte offset of every line start.
func lineOffsets(src string) []int {
	offsets := []int{0}
	for i := 0; i < len(src); i++ {
		if src[i] == '\n' {
			offsets = append(offsets, i+1)
		}
	}
	return offsets
}

func lineAt(src string, start int) string {
	if start >= len(src) {
		return ""
	}
	if end := strings.IndexByte(src[start:], '\n'); end >= 0 {
		return src[start : start+end]
	}
	return src[start:]
}

// atxHeading parses a leading # sequence and its title text.
func atxHeading(line string) (int, string, bool) {
	level := 0
	for level < len(line) && line[level] == '#' {
		level++
	}
	if level == 0 || level > 6 {
		return 0, "", false
	}
	rest := line[level:]
	if rest != "" && rest[0] != ' ' && rest[0] != '\t' {
		return 0, "", false
	}
	text := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(rest), "#"))
	if text == "" {
		return 0, "", false
	}
	return level, text, true
}

// parseHeadings collects ATX headings outside fenced code blocks.
func parseHeadings(src string) []Heading {
	var heads []Heading
	inFence := false
	fence := ""
	for i, off := range lineOffsets(src) {
		line := lineAt(src, off)
		trimmed := strings.TrimLeft(line, " ")
		if len(line)-len(trimmed) > 3 {
			continue
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			mark := trimmed[:3]
			if !inFence {
				inFence, fence = true, mark
			} else if mark == fence {
				inFence = false
			}
			continue
		}
		if inFence {
			continue
		}
		level, text, ok := atxHeading(trimmed)
		if !ok {
			continue
		}
		heads = append(heads, Heading{Level: level, Text: text, Start: off, Line: i + 1})
	}
	return heads
}

// sections turns headings into byte ranges with ancestor paths.
func sections(src string, heads []Heading) []section {
	secs := make([]section, 0, len(heads)+1)
	if len(heads) == 0 || heads[0].Start > 0 {
		end := len(src)
		if len(heads) > 0 {
			end = heads[0].Start
		}
		secs = append(secs, section{start: 0, end: end, line: 1})
	}
	stack := make([]Heading, 0, 6)
	for i, h := range heads {
		for len(stack) > 0 && stack[len(stack)-1].Level >= h.Level {
			stack = stack[:len(stack)-1]
		}
		stack = append(stack, h)
		end := len(src)
		if i+1 < len(heads) {
			end = heads[i+1].Start
		}
		path := make([]string, len(stack))
		for j, anc := range stack {
			path[j] = anc.Text
		}
		secs = append(secs, section{start: h.Start, end: end, path: path, level: h.Level, line: h.Line})
	}
	return secs
}

func trimBounds(src string, start, end int) (int, int) {
	for start < end && strings.ContainsRune(" \t\r\n", rune(src[start])) {
		start++
	}
	for end > start && strings.ContainsRune(" \t\r\n", rune(src[end-1])) {
		end--
	}
	return start, end
}

// splitRange cuts one section into budget-sized byte ranges.
func splitRange(src string, start, end, maxChars int) [][2]int {
	start, end = trimBounds(src, start, end)
	var out [][2]int
	for start < end {
		if end-start <= maxChars {
			out = append(out, [2]int{start, end})
			break
		}
		cut := start + maxChars
		best := -1
		for i := start; i < cut-1; i++ {
			if src[i] == '\n' && src[i+1] == '\n' {
				best = i + 1
			}
		}
		if best <= start {
			best = cut
			for i := cut; i > start; i-- {
				if src[i-1] == '\n' {
					best = i
					break
				}
			}
		}
		if best <= start {
			best = cut
		}
		if s, e := trimBounds(src, start, best); s < e {
			out = append(out, [2]int{s, e})
		}
		start = best
	}
	return out
}

// ChunkFile splits src into chunks no larger than maxChars bytes.
func ChunkFile(path, src string, maxChars int) ([]Chunk, error) {
	if maxChars <= 0 {
		return nil, ErrMaxChars
	}
	offsets := lineOffsets(src)
	chunks := make([]Chunk, 0, 8)
	for _, sec := range sections(src, parseHeadings(src)) {
		for _, r := range splitRange(src, sec.start, sec.end, maxChars) {
			text := src[r[0]:r[1]]
			chunks = append(chunks, Chunk{
				Path:        path,
				Index:       len(chunks),
				HeadingPath: append([]string{}, sec.path...),
				Level:       sec.level,
				Start:       r[0],
				End:         r[1],
				FirstLine:   lineOf(offsets, r[0]),
				LastLine:    lineOf(offsets, r[1]-1),
				Chars:       len(text),
				Text:        text,
			})
		}
	}
	return chunks, nil
}

// lineOf maps a byte offset to a 1-based line number.
func lineOf(offsets []int, pos int) int {
	lo, hi := 0, len(offsets)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if offsets[mid] <= pos {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo + 1
}
