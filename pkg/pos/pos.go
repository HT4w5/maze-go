package pos

type Pos struct {
	X int
	Y int
}

type Vec struct {
	X int
	Y int
}

func (p Pos) Add(v Vec) *Pos {
	return &Pos{
		X: p.X + v.X,
		Y: p.Y + v.Y,
	}
}

func (p Pos) Equals(o Pos) bool {
	return p.X == o.X && p.Y == o.Y
}

func (v Vec) Invert() *Vec {
	return &Vec{
		X: -v.X,
		Y: -v.Y,
	}
}

func NewPos(x int, y int) Pos {
	return Pos{
		X: x,
		Y: y,
	}
}

func NewVec(x int, y int) Vec {
	return Vec{
		X: x,
		Y: y,
	}
}
