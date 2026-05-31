package geometry

import "math"

type Polygon []Point

func (p Polygon) IsClosed() bool {
	if len(p) < 4 {
		return false
	}
	return p[0].Equal(p[len(p)-1])
}

func (p Polygon) Area() float64 {
	if len(p) < 4 {
		return 0
	}
	var sum float64
	for i := 0; i < len(p)-1; i++ {
		sum += p[i].X*p[i+1].Y - p[i+1].X*p[i].Y
	}
	return math.Abs(sum) / 2
}

func (p Polygon) ContainsPoint(point Point) bool {
	if !p.IsClosed() {
		return false
	}

	inside := false
	for i, j := 0, len(p)-1; i < len(p); j, i = i, i+1 {
		pi := p[i]
		pj := p[j]
		intersects := ((pi.Y > point.Y) != (pj.Y > point.Y)) &&
			(point.X < (pj.X-pi.X)*(point.Y-pi.Y)/(pj.Y-pi.Y)+pi.X)
		if intersects {
			inside = !inside
		}
	}
	return inside || p.onBoundary(point)
}

func (p Polygon) SelfIntersects() bool {
	if !p.IsClosed() {
		return false
	}

	for i := 0; i < len(p)-1; i++ {
		a1 := p[i]
		a2 := p[i+1]
		for j := i + 1; j < len(p)-1; j++ {
			if adjacentSegments(i, j, len(p)-1) {
				continue
			}
			b1 := p[j]
			b2 := p[j+1]
			if segmentsIntersect(a1, a2, b1, b2) {
				return true
			}
		}
	}
	return false
}

func (p Polygon) onBoundary(point Point) bool {
	for i := 0; i < len(p)-1; i++ {
		if pointOnSegment(point, p[i], p[i+1]) {
			return true
		}
	}
	return false
}

func adjacentSegments(i, j, segmentCount int) bool {
	if absInt(i-j) == 1 {
		return true
	}
	return i == 0 && j == segmentCount-1
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func segmentsIntersect(a1, a2, b1, b2 Point) bool {
	o1 := orientation(a1, a2, b1)
	o2 := orientation(a1, a2, b2)
	o3 := orientation(b1, b2, a1)
	o4 := orientation(b1, b2, a2)

	if o1 != o2 && o3 != o4 {
		return true
	}
	if o1 == 0 && pointOnSegment(b1, a1, a2) {
		return true
	}
	if o2 == 0 && pointOnSegment(b2, a1, a2) {
		return true
	}
	if o3 == 0 && pointOnSegment(a1, b1, b2) {
		return true
	}
	if o4 == 0 && pointOnSegment(a2, b1, b2) {
		return true
	}
	return false
}

func orientation(a, b, c Point) int {
	const epsilon = 1e-9
	value := (b.Y-a.Y)*(c.X-b.X) - (b.X-a.X)*(c.Y-b.Y)
	if math.Abs(value) < epsilon {
		return 0
	}
	if value > 0 {
		return 1
	}
	return 2
}

func pointOnSegment(p, a, b Point) bool {
	const epsilon = 1e-9
	cross := (p.Y-a.Y)*(b.X-a.X) - (p.X-a.X)*(b.Y-a.Y)
	if math.Abs(cross) > epsilon {
		return false
	}
	return p.X <= math.Max(a.X, b.X)+epsilon &&
		p.X >= math.Min(a.X, b.X)-epsilon &&
		p.Y <= math.Max(a.Y, b.Y)+epsilon &&
		p.Y >= math.Min(a.Y, b.Y)-epsilon
}
