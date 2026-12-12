package main

import (
	"bufio"
	"fmt"
	"slices"

	//"math"
	"os"
	//"slices"
)

const Filename = "input.txt"

const VeryHigh = 999999999

const (
	Shelter = 'S'
	Path    = '.'
	Robot   = '@'
	Crystal = '#'
	Visted  = 'V'
)

type Map [][]rune

var Maps []*Map

type Coord struct {
	x int
	y int
}

// findShortestPath takes a ptr to a Map and the x
// and y coordinate of a robat and returns the shortest distance
// to the safe
func findShortestPath(mapPtr *Map, x int, y int) int {

	availablePaths := make([]Coord, 0)

	directions := make([]Coord, 4)
	directions[0] = Coord{x + 1, y}
	directions[1] = Coord{x - 1, y}
	directions[2] = Coord{x, y + 1}
	directions[3] = Coord{x, y - 1}

	for i := range directions {
		c := directions[i]
		if (*mapPtr)[c.x][c.y] == Path {
			(*mapPtr)[c.x][c.y] = Visted
			availablePaths = append(availablePaths, c)
		} else if (*mapPtr)[c.x][c.y] == Shelter {
			return 1
		}
	}

	(*mapPtr)[x][y] = Visted

	if len(availablePaths) == 0 {
		return VeryHigh
	}

	results := make([]int, 0)
	for i := range availablePaths {
		c := availablePaths[i]
		results = append(results, findShortestPath(mapPtr, c.x, c.y))
	}

	return 1 + slices.Min(results)

}

func findPaths(area *Map) int {
	xDim := len(*area)
	yDim := len((*area)[0])

	total := 0
	numRobots := 0

	for x := range xDim {
		for y := range yDim {
			if (*area)[x][y] == Robot {
				total = total + findShortestPath(area, x, y)
				numRobots++
			}
		}
	}

	fmt.Println(numRobots)

	return total
}

func newMap() *Map {
	new := make(Map, 0)
	return &new
}

func main() {
	file, ferr := os.Open(Filename)

	if ferr != nil {
		panic(ferr)
	}

	scanner := bufio.NewScanner(file)

	// Parse each line and create Map

	curMap := newMap()

	for scanner.Scan() {
		line := scanner.Text()

		if len(line) == 0 {
			Maps = append(Maps, curMap)
			curMap = newMap()
			continue
		}

		*curMap = append(*curMap, []rune(line))
	}

	Maps = append(Maps, curMap)

	total := 1
	for i := range Maps {
		a := findPaths(Maps[i])
		total = total * a
		fmt.Println(a)
	}

	fmt.Printf("ans is %d\n", total)

}
