package main

import (
	"bufio"
	"fmt"
	"slices"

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

const VisitPattern = "oygbvr"

func makeNewPath(waypoints *string) *string {

	// Count how many of each letter

	counts := make(map[byte]int)

	for i := range *waypoints {
		var char byte = (*waypoints)[i]
		_, e := counts[char]

		if !e {
			counts[char] = 1
		} else {
			counts[char]++
		}
	}

	fmt.Println(counts)

	// Recreate string in order from map
	outString := make([]byte, 0)

	patternByte := []byte(VisitPattern)

	for b := range slices.Backward(patternByte) {
		c := VisitPattern[b]
		for i := 0; i < counts[c]; i++ {
			outString = append(outString, c)
		}
	}
	out := string(outString)

	return &out
}

func main() {
	file, ferr := os.Open(Filename)

	if ferr != nil {
		panic(ferr)
	}

	scanner := bufio.NewScanner(file)

	distance := 0
	var last byte = 'r'

	// Parse each line
	for scanner.Scan() {
		line := scanner.Text()

		path := makeNewPath(&line)
		fmt.Println(*path)

		for w := range len(line) {
			distance += distToWayPoint((*path)[w], last)
			last = (*path)[w]
		}
	}

	fmt.Printf("ans is %d\n", distance)

}
