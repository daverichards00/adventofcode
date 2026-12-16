package main

import (
	"fmt"

	"github.com/daverichards00/adventofcode/internal/file"
	"github.com/daverichards00/adventofcode/internal/spatial"
)

func main() {
	fmt.Println("Day 03")

	input := file.Load("cmd/2026/day03/input.txt")

	m := make(map[spatial.Point2D]struct{})
	var sorted []spatial.Point2D
	for y, line := range input {
		for x, c := range line {
			if c == '#' {
				m[spatial.NewPoint2D(x, y)] = struct{}{}
				sorted = append(sorted, spatial.NewPoint2D(x, y))
			}
		}
	}

	fmt.Println("Part A:")
	var partA int
	for i := 0; i < len(sorted)-1; i++ {
		maxY := sorted[i].Y()
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].Y() > maxY {
				break
			}
			if isSquare(m, sorted[i], sorted[j]) {
				partA++
			}
		}
	}
	fmt.Printf("Number of squares: %d\n\n", partA)

	fmt.Println("Part B:")
	var partB int
	for i := 0; i < len(sorted)-1; i++ {
		minX := sorted[i].X() + 1
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].X() < minX {
				continue
			}
			if isSquare(m, sorted[i], sorted[j]) {
				partB++
			}
		}
	}
	fmt.Printf("Number of squares including rotated: %d\n\n", partB)
}

func isSquare(m map[spatial.Point2D]struct{}, a, b spatial.Point2D) bool {
	// Assumes a and b exist
	v := a.To(b)
	p := b
	for range 2 { // Check remaining 2 points
		v = v.RotateClockwise90()
		p = p.Add(v)
		if _, ok := m[p]; !ok {
			return false
		}
	}
	return true
}
