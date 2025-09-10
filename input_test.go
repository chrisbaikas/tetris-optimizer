package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// writeTempFile writes a temp file with content
func writeTempFile(t *testing.T, name, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	return path
}

// cellCount returns number of filled cells
func cellCount(s shape) int {
	return len(s.cells)
}

func TestReadShapes_TwoShapes_WithBlankSeparator(t *testing.T) {
	// two 4x4 blocks separated by one blank line, no trailing newline
	content := "" +
		"....\n" +
		".##.\n" +
		".##.\n" +
		"....\n" +
		"\n" +
		"....\n" +
		"##..\n" +
		"##..\n" +
		"...."

	path := writeTempFile(t, "shapes.txt", content)

	shs, err := readShapes(path)
	if err != nil {
		t.Fatalf("readShapes error: %v", err)
	}
	if len(shs) != 2 {
		t.Fatalf("expected 2 shapes, got %d", len(shs))
	}
	// each must have 4 cells
	if cellCount(shs[0]) != 4 || cellCount(shs[1]) != 4 {
		t.Fatalf("expected 4 cells per shape, got %d and %d", cellCount(shs[0]), cellCount(shs[1]))
	}
}

func TestReadShapes_SingleShape_NoTrailingNewline(t *testing.T) {
	// single shape without trailing newline
	content := "" +
		"....\n" +
		".##.\n" +
		".##.\n" +
		"...." // no \n at EOF

	path := writeTempFile(t, "one.txt", content)

	shs, err := readShapes(path)
	if err != nil {
		t.Fatalf("readShapes error: %v", err)
	}
	if len(shs) != 1 {
		t.Fatalf("expected 1 shape, got %d", len(shs))
	}
	if cellCount(shs[0]) != 4 {
		t.Fatalf("expected 4 cells, got %d", cellCount(shs[0]))
	}
}

func TestReadShapes_EmptyFile_Error(t *testing.T) {
	// empty file should be invalid format
	path := writeTempFile(t, "empty.txt", "")

	shs, err := readShapes(path)
	if err == nil {
		t.Fatalf("expected error for empty file, got nil with %d shapes", len(shs))
	}
	if !errors.Is(err, errInvalidFormat) {
		t.Fatalf("expected errInvalidFormat, got %v", err)
	}
}

func TestReadShapes_ExtraBlankLines_AreIgnored(t *testing.T) {
	// leading, multiple mid, and trailing blank lines
	content := "" +
		"\n\n" +
		"....\n" +
		".##.\n" +
		".##.\n" +
		"....\n" +
		"\n\n\n" +
		"....\n" +
		"..##\n" +
		"..##\n" +
		"....\n" +
		"\n"

	path := writeTempFile(t, "blanks.txt", content)

	shs, err := readShapes(path)
	if err != nil {
		t.Fatalf("readShapes error: %v", err)
	}
	if len(shs) != 2 {
		t.Fatalf("expected 2 shapes, got %d", len(shs))
	}
}

func TestAddShape_EmptyLines_NoOp(t *testing.T) {
	// passing empty lines should not append a shape
	var shapes []shape
	out, err := addShape(nil, shapes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 0 {
		t.Fatalf("expected 0 shapes, got %d", len(out))
	}

	out, err = addShape([]string{}, shapes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 0 {
		t.Fatalf("expected 0 shapes, got %d", len(out))
	}
}

func TestAddShape_ValidLines_Appends(t *testing.T) {
	// valid 2x2 O shape centered
	lines := []string{
		"....",
		".##.",
		".##.",
		"....",
	}
	var shapes []shape

	out, err := addShape(lines, shapes)
	if err != nil {
		t.Fatalf("addShape error: %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("expected 1 shape, got %d", len(out))
	}
	if cellCount(out[0]) != 4 {
		t.Fatalf("expected 4 cells, got %d", cellCount(out[0]))
	}
	// width/height should be 2x2 after normalization
	if out[0].width != 2 || out[0].height != 2 {
		t.Fatalf("expected bbox 2x2, got %dx%d", out[0].width, out[0].height)
	}
	// min x,y of cells should be 0 after normalization
	minX, minY := 99, 99
	for _, c := range out[0].cells {
		if c.x < minX {
			minX = c.x
		}
		if c.y < minY {
			minY = c.y
		}
	}
	if minX != 0 || minY != 0 {
		t.Fatalf("expected normalized top-left at (0,0), got (%d,%d)", minX, minY)
	}
}

func TestAddShape_InvalidLines_Error(t *testing.T) {
	// malformed lines (wrong row count/width/invalid chars)
	badCases := [][]string{
		{"##", "#"},                          // wrong row count
		{"AB..", "....", "....", "...."},     // invalid chars
		{"...", "..", "...."},                // wrong row count
		{".....", ".....", ".....", "....."}, // wrong width
	}

	for i, lines := range badCases {
		var shapes []shape
		if _, err := addShape(lines, shapes); err == nil {
			t.Fatalf("case %d: expected error for invalid lines, got nil", i)
		}
	}
}

func TestAddShape_NotFourHashes_Error(t *testing.T) {
	// only 3 hashes should fail
	lines := []string{
		"....",
		".#..",
		".#..",
		".#..",
	}
	var shapes []shape
	if _, err := addShape(lines, shapes); err == nil {
		t.Fatalf("expected error for not exactly 4 hashes")
	}
}

func TestAddShape_Disconnected_Error(t *testing.T) {
	// four hashes but disconnected should fail
	lines := []string{
		"#..#",
		"....",
		"....",
		"#..#",
	}
	var shapes []shape
	if _, err := addShape(lines, shapes); err == nil {
		t.Fatalf("expected error for disconnected tetromino")
	}
}
