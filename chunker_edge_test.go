package main

import "testing"

func TestChunkFileEmpty(t *testing.T) {
	chunks, err := ChunkFile("empty.md", "", 100)
	if err != nil {
		t.Fatalf("ChunkFile: %v", err)
	}
	if len(chunks) != 0 {
		t.Fatalf("expected no chunks, got %d", len(chunks))
	}
}

func TestChunkFileHeadingOnly(t *testing.T) {
	chunks, err := ChunkFile("title.md", "# Title\n", 100)
	if err != nil {
		t.Fatalf("ChunkFile: %v", err)
	}
	if len(chunks) != 1 {
		t.Fatalf("expected one chunk, got %d", len(chunks))
	}
	if chunks[0].Text != "# Title" {
		t.Errorf("chunk text = %q, want %q", chunks[0].Text, "# Title")
	}
	if len(chunks[0].HeadingPath) != 1 || chunks[0].HeadingPath[0] != "Title" {
		t.Errorf("heading path = %v, want [Title]", chunks[0].HeadingPath)
	}
}
