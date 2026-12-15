package main

import (
	"fmt"
	"maps"
	"slices"

	"github.com/daverichards00/adventofcode/internal/convert"
	"github.com/daverichards00/adventofcode/internal/file"
)

func main() {
	fmt.Println("Day 01")

	input := file.Load("cmd/2026/day01/input.txt")
	freqs := make(map[int]int)
	for _, line := range input {
		i := convert.StrToInt(line)
		freqs[i] = freqs[i] + 1
	}

	fmt.Println("Part A:")
	sorted := slices.SortedFunc(maps.Keys(freqs), func(a int, b int) int {
		return freqs[a] - freqs[b]
	})
	partA := 1
	for _, a := range sorted[len(sorted)-3:] {
		partA *= a
	}
	fmt.Printf("Product of the of the 3 most common IDs: %d\n\n", partA)

	fmt.Println("Part B:")
	partB := 1
	for _, b := range sorted[0:3] {
		partB *= b
	}
	fmt.Printf("Product of the of the 3 least common IDs: %d\n\n", partB)
}
