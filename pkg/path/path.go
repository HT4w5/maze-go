package path

import (
	"fmt"

	"github.com/HT4w5/maze-go/pkg/maze"
	"github.com/HT4w5/maze-go/pkg/pos"
	"github.com/HT4w5/maze-go/pkg/utils"
)

type Path struct {
	maze  *maze.Maze
	path  [][]*pos.Vec
	found bool
}

func New(m *maze.Maze) *Path {
	p := &Path{
		maze: m,
		path: utils.Make2DVecSlice(m.GetWidth(), m.GetHeight()),
	}

	entrance := p.maze.GetEntrance()
	p.path[entrance.X][entrance.Y] = &pos.Vec{
		X: 0,
		Y: 0,
	}

	if p.search(p.maze.GetEntrance()) {
		fmt.Println("Path found")
		m.SetTile(*entrance, 2)
		p.found = true
	} else {
		fmt.Println("Path not found")
		p.found = false
	}

	return p
}

func (pt *Path) search(p *pos.Pos) bool {
	pt.maze.SetTile(*p, 2)
	if p.Equals(*pt.maze.GetExit()) {
		return true
	}
	adjs := pt.getAdjacentVecs(p)
	if len(adjs) == 0 {
		pt.maze.SetTile(*p, 0)
		return false
	}

	for _, v := range adjs {
		newPos := p.Add(v)
		if pt.search(newPos) {
			return true
		}
	}
	pt.maze.SetTile(*p, 0)
	return false
}

func (pt *Path) getAdjacentVecs(p *pos.Pos) []pos.Vec {
	adjs := make([]pos.Vec, 0)
	width := len(pt.path)
	height := len(pt.path[0])

	// North
	if p.Y <= height-2 && pt.maze.Get(*p.Add(pos.Vec{
		X: 0,
		Y: 1,
	})) == 0 {
		adjs = append(adjs, pos.Vec{
			X: 0,
			Y: 1,
		})
	}
	// South
	if p.Y >= 1 && pt.maze.Get(*p.Add(pos.Vec{
		X: 0,
		Y: -1,
	})) == 0 {
		adjs = append(adjs, pos.Vec{
			X: 0,
			Y: -1,
		})
	}
	// East
	if p.X <= width-2 && pt.maze.Get(*p.Add(pos.Vec{
		X: 1,
		Y: 0,
	})) == 0 {
		adjs = append(adjs, pos.Vec{
			X: 1,
			Y: 0,
		})
	}
	// West
	if p.X >= 1 && pt.maze.Get(*p.Add(pos.Vec{
		X: -1,
		Y: 0,
	})) == 0 {
		adjs = append(adjs, pos.Vec{
			X: -1,
			Y: 0,
		})
	}

	return adjs
}
