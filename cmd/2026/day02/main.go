package main

import (
	"fmt"
	"strings"

	"github.com/daverichards00/adventofcode/internal/file"
)

const waypoints = "roygbv"

func main() {
	fmt.Println("Day 02")

	input := file.Load("cmd/2026/day02/input.txt")
	prog := input[0]

	fmt.Println("Part A:")
	fmt.Printf("The distance the robot would travel: %d\n\n", totalDist(prog))

	fmt.Println("Part B:")
	partB := len(prog) * len(waypoints)
	for i := 1; i < len(waypoints); i++ {
		// Reduce by the steps lost by dropping to a nearer waypoint
		if strings.Contains(prog, waypoints[i:i+1]) {
			partB -= len(waypoints) - i
			break
		}
	}
	fmt.Printf("Max distance for rearranged program: %d\n\n", partB)
}

func totalDist(prog string) int {
	var total int
	points := waypoints[0:1] + prog
	for i := 0; i < len(points)-1; i++ {
		total += dist(rune(points[i]), rune(points[i+1]))
	}
	return total
}

func dist(a, b rune) int {
	ap, bp := strings.IndexRune(waypoints, a), strings.IndexRune(waypoints, b)
	if bp > ap {
		return bp - ap
	}
	return (bp + len(waypoints)) - ap
}
