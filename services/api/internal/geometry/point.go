package geometry

type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

func (p Point) Equal(other Point) bool {
	return p.X == other.X && p.Y == other.Y
}
