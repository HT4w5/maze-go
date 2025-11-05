package utils

import "github.com/HT4w5/maze-go/pkg/pos"

func Make2DIntSlice(w int, h int, v int) [][]int {
	s := make([][]int, w)

	for i := range s {
		s[i] = make([]int, h)

		for j := range h {
			s[i][j] = v
		}
	}

	return s
}

func Make2DVecSlice(w int, h int) [][]*pos.Vec {
	s := make([][]*pos.Vec, w)

	for i := range s {
		s[i] = make([]*pos.Vec, h)
	}

	return s
}
