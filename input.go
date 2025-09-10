package main

import (
	"bufio"
	"io"
	"os"
	"strings"
)

// readShapes reads tetromino shapes from a file.
// Shapes are separated by blank lines.
func readShapes(filename string) ([]shape, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader := bufio.NewReader(f)
	shapes := make([]shape, 0, 16) // small prealloc
	current := make([]string, 0, 4)

	// flush appends the current buffer as a shape and resets it
	flush := func() error {
		var err error
		shapes, err = addShape(current, shapes)
		current = current[:0]
		return err
	}

	for {
		line, rerr := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		eof := rerr == io.EOF

		// treat all non-EOF errors as fatal
		if rerr != nil && !eof {
			return nil, rerr
		}

		// add last line if file ends without trailing newline
		if eof && line != "" {
			current = append(current, line)
		}

		// blank line or EOF terminates a shape
		if line == "" || eof {
			if err := flush(); err != nil {
				return nil, err
			}
			if eof {
				break
			}
			continue
		}

		// accumulate non-blank line
		current = append(current, line)
	}

	if len(shapes) == 0 {
		return nil, errInvalidFormat
	}
	return shapes, nil
}

func addShape(lines []string, shapes []shape) ([]shape, error) {
	// no block to parse
	if len(lines) == 0 {
		return shapes, nil
	}

	// require exactly 4 rows
	if len(lines) != 4 {
		return shapes, errInvalidFormat
	}

	cells := make([]cell, 0, 4)
	minX, minY := 3, 3 // top-left tracker
	maxX, maxY := 0, 0 // bottom-right tracker
	hashes := 0

	// scan the 4x4 block
	for y := range 4 {
		row := lines[y]

		// each row must be exactly 4 chars
		if len(row) != 4 {
			return shapes, errInvalidFormat
		}

		for x := range 4 {
			ch := row[x]
			switch ch {
			case '#':
				hashes++
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
				cells = append(cells, cell{x, y})
			case '.':
				// ok: empty
			default:
				return shapes, errInvalidFormat // invalid char
			}
		}
	}

	// must have exactly 4 filled cells
	if hashes != 4 {
		return shapes, errInvalidFormat
	}

	// connectivity check using 4-neighborhood
	present := make(map[cell]bool, 4)
	for _, c := range cells {
		present[c] = true // mark filled
	}

	visited := make(map[cell]bool, 4)
	stack := []cell{cells[0]}
	visited[cells[0]] = true // start visit

	dirs := [4]cell{
		{1, 0},  // right
		{-1, 0}, // left
		{0, 1},  // down
		{0, -1}, // up
	}

	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, d := range dirs {
			nb := cell{cur.x + d.x, cur.y + d.y}
			if !present[nb] || visited[nb] {
				continue // not filled or already visited
			}
			visited[nb] = true
			stack = append(stack, nb)
		}
	}

	if len(visited) != 4 {
		return shapes, errInvalidFormat // not a single connected tetromino
	}

	// normalize cells so that top-left is (0,0)
	for i := range cells {
		cells[i].x -= minX
		cells[i].y -= minY
	}

	// compute bounding box
	w := maxX - minX + 1
	h := maxY - minY + 1

	// append parsed shape
	return append(shapes, shape{cells: cells, width: w, height: h}), nil
}
