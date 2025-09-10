package main

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

// orientationsCanonical returns unique orientations using rotations only (no flips).
func (s *solver) orientationsCanonical(sh shape) []shape {
	// use cache to avoid recomputing the 4 rotations for identical base shapes
	key := keyFor(sh.cells)
	if oris, ok := s.oriCache[key]; ok {
		return oris // return from cache if present
	}

	// seen holds keys of already added orientations
	seen := make(map[string]bool)
	orientations := make([]shape, 0, 4)

	push := func(shp shape) {
		keyStr := keyFor(shp.cells)
		if !seen[keyStr] {
			seen[keyStr] = true
			orientations = append(orientations, shp)
		}
	}

	base := sh
	for range 4 {
		push(base)            // push current rotation
		base = rotate90(base) // rotate for next iteration
	}

	s.oriCache[key] = orientations
	return orientations
}

// keyFor creates a unique key for a set of cells (for canonical identity).
func keyFor(cells []cell) string {
	cellsCopy := make([]cell, len(cells))
	copy(cellsCopy, cells)

	// sort by y first, then x
	slices.SortFunc(cellsCopy, func(a, b cell) int {
		if a.y != b.y {
			return cmp.Compare(a.y, b.y)
		}
		return cmp.Compare(a.x, b.x)
	})

	var sb strings.Builder
	for _, c := range cellsCopy {
		// use "x,y;" instead of raw bytes for safety
		sb.WriteString(strconv.Itoa(c.x))
		sb.WriteByte(',')
		sb.WriteString(strconv.Itoa(c.y))
		sb.WriteByte(';')
	}
	return sb.String()
}

// rotate90 rotates a shape 90 degrees clockwise.
// Matrix rotation 90° formula (adapted for grid indices):
// (x, y) → (height - 1 - y, x)
func rotate90(s shape) shape {
	newCells := make([]cell, len(s.cells))
	for i, c := range s.cells {
		newCells[i] = cell{s.height - 1 - c.y, c.x}
	}
	return shape{cells: newCells, width: s.height, height: s.width}
}
