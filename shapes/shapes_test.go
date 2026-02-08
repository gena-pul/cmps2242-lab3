//shapes_test.go :
package main

import (
	"testing"
)

const eps = 0.0001

func almostEqual(a, b float64) bool {
    if a > b {
        return a-b < eps
    }
    return b-a < eps
}

func TestRectangleArea(t *testing.T) {
    r := Rectangle{Width: 4, Height: 5}
    if !almostEqual(r.Area(), 20) {
        t.Errorf("expected 20, got %v", r.Area())
    }
}

func TestRectanglePerimeter(t *testing.T) {
    r := Rectangle{Width: 4, Height: 5}
    if !almostEqual(r.Perimeter(), 18) {
        t.Errorf("expected 18, got %v", r.Perimeter())
    }
}

func TestRectangleScale(t *testing.T) {
    r := Rectangle{Width: 2, Height: 3}
    r.Scale(2)
    if r.Width != 4 || r.Height != 6 {
        t.Errorf("scale failed: %+v", r)
    }
}

func TestCircleArea(t *testing.T) {
    c := Circle{Radius: 2}
    if !almostEqual(c.Area(), 4*3.14159) {
        t.Errorf("circle area wrong")
    }
}

func TestCirclePerimeter(t *testing.T) {
    c := Circle{Radius: 2}
    if !almostEqual(c.Perimeter(), 2*3.14159*2) {
        t.Errorf("circle perimeter wrong")
    }
}

func TestCircleScale(t *testing.T) {
    c := Circle{Radius: 2}
    c.Scale(3)
    if c.Radius != 6 {
        t.Errorf("expected radius 6, got %v", c.Radius)
    }
}

func TestTriangleArea(t *testing.T) {
    t1 := Triangle{Base: 6, Height: 4}
    if !almostEqual(t1.Area(), 12) {
        t.Errorf("triangle area wrong")
    }
}

func TestTrianglePerimeter(t *testing.T) {
    t1 := Triangle{Base: 5, Height: 4}
    if t1.Perimeter() != 15 {
        t.Errorf("expected 15, got %v", t1.Perimeter())
    }
}

func TestTriangleScale(t *testing.T) {
    t1 := Triangle{Base: 3, Height: 4}
    t1.Scale(2)
    if t1.Base != 6 || t1.Height != 8 {
        t.Errorf("scale failed: %+v", t1)
    }
}




	
