package main

import (
	"bufio"
	"fmt"

	//"math"
	"os"
	//"slices"
	//"strconv"
)

const Filename = "input.txt"

const Pattern = "roygbv"

// distToWayPoint takes in the next waypoint and the
// current type of waypoint, and returns the distance
// travelled to the next waypoint
func distToWayPoint(target byte, curLoc byte) int {

	distTraveled := 0
	loc := 0

	// Find current loc

	for i := 0; i < 6; i++ {
		if Pattern[i] == curLoc {
			loc = i
			break
		}
	}

	const wrap = len(Pattern)

	for {
		loc++
		loc = loc % wrap
		distTraveled++
		if Pattern[loc] == target {
			return distTraveled
		}
	}

}

const Tree = '#'
const Ground = '.'

// countSquares counts the squares starting at coordinates x and y
// from upper left, 0 0 based
func countSquares(forest *[]string, x int, y int) int {

	// If x, y isn't a tree, 0
	if (*forest)[x][y] == Ground {
		return 0
	}

	count := 0

	lenRow := len((*forest)[0])

	// find candidate squares by traversing top
	for i := y + 1; i < lenRow; i++ {
		if (*forest)[x][i] == Ground {
			continue
		}

		// x, y and x, i are trees, now check other corners
		//
		offset := i - y

		// out of bounds check
		if x+offset >= lenRow {
			continue
		}

		if (*forest)[x+offset][y] == Ground {
			continue
		}

		if (*forest)[x+offset][i] == Ground {
			continue
		}

		count++
	}
	return count
}

func main() {
	file, ferr := os.Open(Filename)

	if ferr != nil {
		panic(ferr)
	}

	scanner := bufio.NewScanner(file)

	forest := make([]string, 0)

	count := 0

	// Parse each line
	for scanner.Scan() {
		line := scanner.Text()

		forest = append(forest, line)

	}

	for x := 0; x < len(forest[0]); x++ {
		for y := 0; y < len(forest); y++ {
			count += countSquares(&forest, x, y)
		}
	}

	fmt.Printf("ans is %d\n", count)

}
