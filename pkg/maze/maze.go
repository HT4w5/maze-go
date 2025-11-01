package maze

import (
	"errors"
	"math/rand"

	"github.com/HT4w5/maze-go/pkg/pos"
)

type Maze struct {
	cfg    *MazeConfig
	random *rand.Rand
	data   [][]bool
}

type MazeConfig struct {
	Width    int
	Height   int
	Seed     int64
	Entrance pos.Pos
	Exit     pos.Pos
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
		data:   make([][]bool, cfg.Width),
	}

	for i := range m.data {
		m.data[i] = make([]bool, cfg.Height)
	}

	return m, nil
}
