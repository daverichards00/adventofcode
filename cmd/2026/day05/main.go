package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/daverichards00/adventofcode/internal/file"
	"github.com/daverichards00/adventofcode/internal/slice"
)

func main() {
	fmt.Println("Day 05")

	input := file.Load("cmd/2026/day05/input.txt")

	var buttons []button
	for b := range strings.SplitSeq(input[0], " ") {
		buttons = append(buttons, newButton(b))
	}

	fmt.Println("Part A:")
	fmt.Printf("Sum of every reachable number within 3 presses: %d\n\n", sumReachable(buttons, 3))

	fmt.Println("Part B:")
	fmt.Printf("Sum of every reachable number: %d\n\n", sumReachable(buttons, 0))
}

func sumReachable(buttons []button, lim int) int {
	vals, prev, i := []int{0}, []int{0}, 0
	for len(prev) > 0 && (lim < 1 || i < lim) {
		var n []int
		for _, v := range prev {
			for _, b := range buttons {
				nv := b.press(v)
				if nv < 10000 && !slices.Contains(vals, nv) && !slices.Contains(n, nv) {
					n = append(n, nv)
				}
			}
		}
		prev = n
		vals = append(vals, n...)
		i++
	}
	return slice.Sum(vals)
}
