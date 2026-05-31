package geometry

import "testing"

func TestPolygonArea(t *testing.T) {
	polygon := Polygon{{0, 0}, {4, 0}, {4, 3}, {0, 3}, {0, 0}}

	if got := polygon.Area(); got != 12 {
		t.Fatalf("expected area 12, got %v", got)
	}
}

func TestPolygonContainsPoint(t *testing.T) {
	polygon := Polygon{{0, 0}, {4, 0}, {4, 3}, {0, 3}, {0, 0}}

	if !polygon.ContainsPoint(Point{2, 1}) {
		t.Fatal("expected point inside polygon")
	}
	if !polygon.ContainsPoint(Point{4, 2}) {
		t.Fatal("expected boundary point to be treated as inside")
	}
	if polygon.ContainsPoint(Point{5, 2}) {
		t.Fatal("expected point outside polygon")
	}
}

func TestPolygonSelfIntersects(t *testing.T) {
	polygon := Polygon{{0, 0}, {4, 4}, {0, 4}, {4, 0}, {0, 0}}

	if !polygon.SelfIntersects() {
		t.Fatal("expected bow-tie polygon to self-intersect")
	}
}

func TestPolygonDoesNotSelfIntersect(t *testing.T) {
	polygon := Polygon{{0, 0}, {4, 0}, {4, 3}, {0, 3}, {0, 0}}

	if polygon.SelfIntersects() {
		t.Fatal("expected rectangle to be valid")
	}
}
