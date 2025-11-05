package maze

import (
	"math/rand"

	"github.com/HT4w5/maze-go/pkg/pos"
	"github.com/HT4w5/maze-go/pkg/utils"
)

func (m *Maze) generate() {
	gWidth := 0
	gHeight := 0
	if m.cfg.Width%2 == 0 {
		gWidth = (m.cfg.Width - 2) / 2
	} else {
		gWidth = (m.cfg.Width - 1) / 2
	}

	if m.cfg.Height%2 == 0 {
		gHeight = (m.cfg.Height - 2) / 2
	} else {
		gHeight = (m.cfg.Height - 1) / 2
	}

	m.exit = &pos.Pos{
		X: gWidth*2 - 1,
		Y: gHeight*2 - 1,
	}

	var graph MazeGraph
	graph = utils.Make2DVecSlice(gWidth, gHeight)

	graph[0][0] = &pos.Vec{
		X: 0,
		Y: 0,
	}

	graph.search(pos.Pos{
		X: 0,
		Y: 0,
	}, m.random)

	for i, v := range graph {
		for j, w := range v {
			p := &pos.Pos{
				X: i*2 + 1,
				Y: j*2 + 1,
			}
			m.SetTile(*p, 0)
			m.SetTile(*(*p).Add(*w), 0)
		}
	}
}

type MazeGraph [][]*pos.Vec

func (m *MazeGraph) search(p pos.Pos, random *rand.Rand) {
	adjs := m.getAdjacentVecs(p)
	if len(adjs) == 0 {
		return
	}

	random.Shuffle(len(adjs), func(i, j int) {
		adjs[i], adjs[j] = adjs[j], adjs[i]
	})

	for _, v := range adjs {
		newPos := p.Add(v)
		(*m)[newPos.X][newPos.Y] = v.Invert()
		m.search(*newPos, random)
	}
}

// No bounds check
func (m *MazeGraph) getAdjacentVecs(p pos.Pos) []pos.Vec {
	adjs := make([]pos.Vec, 0)
	width := len(*m)
	height := len((*m)[0])

	// North
	if p.Y <= height-2 && (*m)[p.X][p.Y+1] == nil {
		adjs = append(adjs, pos.Vec{
			X: 0,
			Y: 1,
		})
	}
	// South
	if p.Y >= 1 && (*m)[p.X][p.Y-1] == nil {
		adjs = append(adjs, pos.Vec{
			X: 0,
			Y: -1,
		})
	}
	// East
	if p.X <= width-2 && (*m)[p.X+1][p.Y] == nil {
		adjs = append(adjs, pos.Vec{
			X: 1,
			Y: 0,
		})
	}
	// West
	if p.X >= 1 && (*m)[p.X-1][p.Y] == nil {
		adjs = append(adjs, pos.Vec{
			X: -1,
			Y: 0,
		})
	}

	return adjs
}
