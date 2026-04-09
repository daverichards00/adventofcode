package main

import (
	"fmt"
	"github.com/daverichards00/adventofcode/internal/file"
	"github.com/daverichards00/adventofcode/internal/pathfinder"
	"github.com/daverichards00/adventofcode/internal/slice"
	"github.com/daverichards00/adventofcode/internal/spatial"
	"slices"
)

func main() {
	fmt.Println("Day 18")

	s := spatial.NewSpace2D[bool]()
	var start spatial.Point2D
	doors := map[spatial.Point2D]rune{}
	keys := map[spatial.Point2D]rune{}

	input := file.Load("cmd/2019/day18/input.txt")
	for y, line := range input {
		for x, r := range line {
			p := spatial.NewPoint2D(x, y)
			switch {
			case r == '#':
				s.Set(p, true)
			case r == '@':
				start = p
			case r >= 65 && r <= 90:
				doors[p] = r
			case r >= 97 && r <= 122:
				keys[p] = r
			}
		}
	}

	fmt.Println("Part A:")
	shortest := findShortest(s, start, doors, keys)
	//fmt.Printf("%+#v\n\n", shortest)
	fmt.Printf("Fewest number of steps to collect all keys: %d\n\n", shortest.stepCount())

	fmt.Println("Part B:")
}

type path struct {
	steps []spatial.Point2D
	keys  []rune
}

func (p path) clone() path {
	return path{
		steps: slices.Clone(p.steps),
		keys:  slices.Clone(p.keys),
	}
}

func (p path) addStep(next spatial.Point2D) path {
	n := p.clone()
	n.steps = append(n.steps, next)
	return n
}

func (p path) addKey(key rune) path {
	if slices.Contains(p.keys, key) {
		return p
	}
	n := p.clone()
	n.keys = append(n.keys, key)
	return n
}

func (p path) canOpen(door rune) bool {
	return slices.Contains(p.keys, door+32)
}

func (p path) current() spatial.Point2D {
	return p.steps[len(p.steps)-1]
}

func (p path) stepCount() int {
	return len(p.steps) - 1
}

func (p path) state() pathState {
	return pathState{
		location:  p.current(),
		stepCount: p.stepCount(),
		keys:      p.keys,
	}
}

type pathState struct {
	location  spatial.Point2D
	stepCount int
	keys      []rune
}

type cache map[spatial.Point2D][]pathState

func (c cache) contains(s pathState) bool {
	existing, ok := c[s.location]
	if !ok {
		return false
	}
	for _, e := range existing {
		if e.stepCount <= s.stepCount && slice.ContainsAll(e.keys, s.keys) {
			return true
		}
	}
	return false
}

func (c cache) add(s pathState) {
	c[s.location] = append(c[s.location], s)
}

var dirs = []spatial.Vector2D{spatial.North2D, spatial.South2D, spatial.West2D, spatial.East2D}

func findShortest(s *spatial.Space2D[bool], start spatial.Point2D, doors, keys map[spatial.Point2D]rune) path {
	pathCache := cache{}

	initial := path{}.addStep(start)
	complete, err := pathfinder.Find([]path{initial}, pathfinder.Fn[path]{
		Next: func(p path) []path {
			var next []path
			for _, d := range dirs {
				nextStep := p.current().Add(d)

				if s.Exists(nextStep) {
					// Wall
					continue
				}

				if door, ok := doors[nextStep]; ok && !p.canOpen(door) {
					// Can't open door
					continue
				}

				nextPath := p.addStep(nextStep)

				if key, ok := keys[nextStep]; ok {
					nextPath = nextPath.addKey(key)
				}

				if pathCache.contains(nextPath.state()) {
					// Beaten by another path
					continue
				}

				pathCache.add(nextPath.state())

				next = append(next, nextPath)
			}
			return next
		},
		Complete: func(p path) bool {
			return len(p.keys) == len(keys)
		},
		Less: func(a, b path) bool {
			if len(a.steps) == len(b.steps) {
				return len(a.keys) > len(b.keys)
			}
			return len(a.steps) < len(b.steps)
		},
	})
	if err != nil {
		panic(err)
	}

	return complete[0]
}
