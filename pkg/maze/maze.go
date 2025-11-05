package maze

import (
	"errors"
	"fmt"
	"math/rand"

	"github.com/HT4w5/maze-go/pkg/pos"
	"github.com/HT4w5/maze-go/pkg/utils"
)

type Maze struct {
	cfg      *MazeConfig
	random   *rand.Rand
	data     [][]int
	entrance *pos.Pos
	exit     *pos.Pos
}

type MazeConfig struct {
	Width  int
	Height int
	Seed   int64
}

func (mc *MazeConfig) validate() error {
	if mc.Width < 16 || mc.Height < 16 {
		return errors.New("Illegal maze size")
	}
	return nil
}

func New(cfg *MazeConfig) (*Maze, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	m := &Maze{
		cfg:    cfg,
		random: rand.New(rand.NewSource(cfg.Seed)),
		data:   utils.Make2DIntSlice(cfg.Width, cfg.Height, 1),
		entrance: &pos.Pos{
			X: 1,
			Y: 1,
		},
	}

	m.generate()
	return m, nil
}

// No bounds check
func (m *Maze) SetTile(p pos.Pos, v int) {
	m.data[p.X][p.Y] = v
}

func (m *Maze) GetWidth() int {
	return m.cfg.Width
}

func (m *Maze) GetHeight() int {
	return m.cfg.Height
}

func (m *Maze) GetEntrance() *pos.Pos {
	return m.entrance
}

func (m *Maze) GetExit() *pos.Pos {
	return m.exit
}

func (m *Maze) Get(p pos.Pos) int {
	return m.data[p.X][p.Y]
}

func (m *Maze) Print() {
	for i := 0; i < m.cfg.Height; i++ {
		for j := 0; j < m.cfg.Width; j++ {
			switch m.data[j][i] {
			case 0:
				fmt.Print(" ")
			case 1:
				fmt.Print("#")
			case 2:
				fmt.Print(".")
			}
		}
		fmt.Print("\n")
	}
}
