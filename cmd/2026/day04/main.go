package main

import (
	"fmt"
	"strings"

	"github.com/daverichards00/adventofcode/internal/file"
)

func main() {
	fmt.Println("Day 04")

	input := file.Load("cmd/2026/day04/input.txt")

	fmt.Println("Part A:")
	var partA int
	for _, line := range input {
		partA += minRepeat(line)
	}
	fmt.Printf("Total number of instructions: %d\n\n", partA)

	fmt.Println("Part B:")
	var merged strings.Builder
	for _, line := range input {
		merged.WriteString(line)
	}
	fmt.Printf("Fewest number of instructions for a single barcode: %d\n\n", minRepeat(merged.String()))
}

func minRepeat(s string) int {
	for l := 1; l < len(s); l++ {
		if canRepeat(s, l) {
			return l
		}
	}
	return len(s)
}

func canRepeat(s string, l int) bool {
	for i := range l {
		for j := i; j < len(s); j += l {
			if s[j] == '?' {
				continue
			}
			for k := j + l; k < len(s); k += l {
				if s[k] != '?' && s[k] != s[j] {
					return false
				}
			}
			break
		}
	}
	return true
}
