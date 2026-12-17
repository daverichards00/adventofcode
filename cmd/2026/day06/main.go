package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/daverichards00/adventofcode/internal/file"
	"github.com/daverichards00/adventofcode/internal/spatial"
)

func main() {
	fmt.Println("Day 06")

	input := file.Load("cmd/2026/day06/input.txt")

	network := make(map[string][]string)
	for _, line := range input {
		p := strings.Split(line, "-")
		pp := strings.Split(p[1], ",")

		network[p[0]] = append(network[p[0]], pp...)

		for _, c := range pp {
			network[c] = append(network[c], p[0])
		}
	}

	m := createNetwork(network)

	fmt.Println("Part A:")
	midY := len(m) / 2
	midX := len(m[midY]) / 2
	fmt.Printf("ID in the middle of the grid: %s\n\n", m[midY][midX])

	fmt.Println("Part B:")
	fn := alignFunc([]anchor{
		{getCoord(m, "1"), spatial.NewPoint2D(47, 30)},
		{getCoord(m, "2"), spatial.NewPoint2D(29, 59)},
		{getCoord(m, "3"), spatial.NewPoint2D(56, 35)},
	})
	partB := fn(getCoord(m, "2026"))
	fmt.Printf("Coordinates of light with ID 2026: %s\n\n", partB.String())
}

func createNetwork(nodes map[string][]string) [][]string {
	m := [][]string{{}}
	seen := make(map[string]struct{})
	// Create top edge
	id, _ := firstKeyFunc(nodes, func(_ string, v []string) bool { return len(v) == 2 })
	m[0] = append(m[0], id)
	seen[id] = struct{}{}
	for {
		nextId, ok := firstKeyFunc(nodes, func(k string, v []string) bool {
			return !keyExists(seen, k) && len(v) == 3 && slices.Contains(v, id)
		})
		if ok {
			id = nextId
			m[0] = append(m[0], id)
			seen[id] = struct{}{}
			continue
		}
		nextId, ok = firstKeyFunc(nodes, func(k string, c []string) bool {
			return !keyExists(seen, k) && len(c) == 2 && slices.Contains(c, id)
		})
		if ok {
			id = nextId
			m[0] = append(m[0], id)
			seen[id] = struct{}{}
			break
		}
		panic("unable to find next node (top edge)")
	}

	// Fill following rows
	w := len(m[0])
	for len(seen) < len(nodes) {
		y := len(m)
		m = append(m, make([]string, w))
		for x := range w {
			nextId, ok := firstKeyFunc(nodes, func(k string, v []string) bool {
				return !keyExists(seen, k) && slices.Contains(v, m[y-1][x])
			})
			if !ok {
				panic("unable to find next node")
			}
			id = nextId
			m[y][x] = id
			seen[id] = struct{}{}
		}
	}

	return m
}

func getCoord(m [][]string, id string) spatial.Point2D {
	for y := range m {
		for x := range m[y] {
			if m[y][x] == id {
				return spatial.NewPoint2D(x, y)
			}
		}
	}
	panic("unable to find coord")
}

type anchor struct {
	orig, dest spatial.Point2D
}

func alignFunc(anchors []anchor) func(spatial.Point2D) spatial.Point2D {
	anchors = slices.Clone(anchors)
	// Translate
	fn := func(p spatial.Point2D) spatial.Point2D { return p.Add(anchors[0].orig.To(anchors[0].dest)) }

	if alignFuncPasses(anchors, fn) {
		return fn
	}

	// Rotate about centre (point 0)
	centre := anchors[0].dest
	for range 3 {
		fn = rotateAbout(centre, fn)
		if alignFuncPasses(anchors, fn) {
			return fn
		}
	}

	// Flip about centre (x-axis)
	fn = flipXAbout(centre, fn)
	if alignFuncPasses(anchors, fn) {
		return fn
	}

	// Rotate again, post-flip
	for range 3 {
		fn = rotateAbout(centre, fn)
		if alignFuncPasses(anchors, fn) {
			return fn
		}
	}

	panic("unable to find alignment function")
}

func rotateAbout(centre spatial.Point2D, fn func(spatial.Point2D) spatial.Point2D) func(spatial.Point2D) spatial.Point2D {
	return func(p spatial.Point2D) spatial.Point2D {
		return centre.Add(centre.To(fn(p)).RotateClockwise90())
	}
}

func flipXAbout(centre spatial.Point2D, fn func(spatial.Point2D) spatial.Point2D) func(spatial.Point2D) spatial.Point2D {
	return func(p spatial.Point2D) spatial.Point2D {
		v := centre.To(fn(p))
		return centre.Add(spatial.NewVector2D(v.X(), -v.Y()))
	}
}

func alignFuncPasses(anchors []anchor, fn func(spatial.Point2D) spatial.Point2D) bool {
	for _, a := range anchors {
		if a.dest != fn(a.orig) {
			return false
		}
	}
	return true
}

func keyExists[K comparable, V any](m map[K]V, k K) bool {
	_, ok := m[k]
	return ok
}

func firstKeyFunc[K comparable, V any](m map[K]V, fn func(K, V) bool) (key K, ok bool) {
	for k, v := range m {
		if fn(k, v) {
			return k, true
		}
	}
	return
}
