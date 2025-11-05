package main

import (
	"math/rand/v2"

	"github.com/HT4w5/maze-go/pkg/maze"
	"github.com/HT4w5/maze-go/pkg/path"
)

func main() {
	m, err := maze.New(&maze.MazeConfig{
		Width:  55,
		Height: 25,
		Seed:   rand.Int64(),
	})

	if err != nil {
		panic(err)
	}

	m.Print()

	path.New(m)

	m.Print()
}
