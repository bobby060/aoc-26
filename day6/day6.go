package main

import (
	"bufio"
	"fmt"
	"math"
	"slices"
	"strings"

	//"math"
	"os"
	//"slices"
	"strconv"
)

// We know the end result is a grid
// 1. Redo list so that we know all connections to all nodes
// 2. Find all corners
// 3. From each corner, find shortest path to all nodes
//   BFS, track visited nodes
// 4. Node with equal paths from all 4 corners is center

const Filename = "input.txt"

var allNodes = make(map[int][]int)

// parseLine takes a line of text and returns
// the node id and its connections
func parseLine(line string) (int, *[]int) {
	splitLine := strings.Split(line, "-")
	connections := strings.Split(splitLine[1], ",")

	connectionsInt := make([]int, 0)

	for i := range connections {

		connectionInt, _ := strconv.Atoi(connections[i])
		connectionsInt = append(connectionsInt, connectionInt)
	}

	id, _ := strconv.Atoi(splitLine[0])
	return id, &connectionsInt
}

func addNode(id int, connections []int) {

	// Add id
	existingConns, exists := allNodes[id]

	if !exists {
		allNodes[id] = connections
	} else {
		for i := range connections {
			if !slices.Contains(existingConns, connections[i]) {
				allNodes[id] = append(allNodes[id], connections[i])
			}
		}
	}

	// Add all connections linking to id
	for i := range connections {
		existingConns, _ = allNodes[connections[i]]

		if !slices.Contains(existingConns, connections[i]) {
			allNodes[connections[i]] = append(allNodes[connections[i]], id)
		}
	}

}

func findCorners() []int {

	var corners = make([]int, 0)

	for id, connections := range allNodes {
		if len(connections) == 2 {
			corners = append(corners, id)
			fmt.Printf("Node is a corner: %v\n", id)
		}
	}

	if len(corners) != 4 {
		panic("Didn't find four corners!")
	}

	return corners
}

func createDistanceMap(cornerId int) *map[int]int {
	var distances = make(map[int]int, 0)

	toVisit := make([]int, 0)

	toVisit = append(toVisit, cornerId)

	// Set distance base case
	distances[cornerId] = 0

	for len(distances) < len(allNodes) {
		nextNode := toVisit[0]
		toVisit = toVisit[1:]
		distanceToNextNode := distances[nextNode]
		// Get connections for next node
		connections := allNodes[nextNode]

		for i := range connections {
			_, visited := distances[connections[i]]

			// SKip this node if already been visited
			if visited {
				continue
			}

			distances[connections[i]] = (distanceToNextNode + 1)
			toVisit = append(toVisit, connections[i])
		}
	}

	fmt.Println(distances)

	return &distances
}

func findCenter(distances []*map[int]int) int {
	baseCorner := *distances[0]
	otherCorners := distances[1:]

	// fmt.Println(baseCorner)

	for id, distance := range baseCorner {
		foundCenter := true

		if id == 0 {
			fmt.Println(baseCorner[id])
		}

		for i := range otherCorners {
			otherMap := *otherCorners[i]
			if otherMap[id] != distance {
				foundCenter = false
			}
		}

		if foundCenter {
			return id
		}
	}

	panic("No center found!")
}

func isEdge(x int, y int) bool {
	sideLen := math.Sqrt(float64(len(allNodes)))
	sideLenInt := int(sideLen)

	return (x == 0 || x == (sideLenInt-1)) || (y == 0 || x == (sideLenInt-1))
}

func findEmpty(grid *[][]int, neighborX int, neighborY int) [][]int {

}

func placeOne(grid *[][]int, neighborX int, neighborY int, id int) {

}

func fillMap(cornerId int) *[][]int {
	// grid is square, so find size

	sideLen := math.Sqrt(float64(len(allNodes)))
	fmt.Println(sideLen)
	sideLenInt := int(sideLen)

	var grid = make([][]int, sideLenInt, sideLenInt)

	// Fill with -1
	for i := 0; i < sideLenInt; i++ {
		for j := 0; j < sideLenInt; j++ {
			grid[i][j] = -1
		}
	}

	grid[0][0] = cornerId

	placed := make(map[int][]int)
	placed[cornerId] = append(placed[cornerId], 0, 0)

	// List of next nodes to place in this round
	thisRound := allNodes[cornerId]

	// Will be placed in next round
	nextRound := make([]int, 0)

	for {
		// Pop next node to place of queue
		next := 0
		for len(thisRound) > 0 {
			next = thisRound[0]
			thisRound = thisRound[1:]

			neighbors := allNodes[next]
			placedNeighbors := make([]int, 0)

			for n := range neighbors {
				neighbor := neighbors[n]
				if _, exists := placed[neighbor]; !exists {
					placedNeighbors = append(placedNeighbors, neighbor)
				}
			}

			if len(neighbors) > 0 && isEdge(placed[neighbors[0]][0], placed[neighbors[0]][1]) {

			} else if len(neighbors) > 2 {

			} else {
				thisRound = append(thisRound, next)
				continue
			}

			// Found a neighbor!

		}

		// Figure out which of its neighbors have already been placed

		// find that neighbors location

		// If not at least two neighbors, put back in queue

	}

	return &grid

}

func main() {
	file, ferr := os.Open(Filename)

	if ferr != nil {
		panic(ferr)
	}

	scanner := bufio.NewScanner(file)

	// Parse each line and create map
	for scanner.Scan() {
		line := scanner.Text()

		id, connections := parseLine(line)
		addNode(id, *connections)
	}

	fmt.Println(allNodes)

	distanceMaps := make([]*map[int]int, 0)

	cornerIds := findCorners()

	for i := range cornerIds {
		distanceMaps = append(distanceMaps, createDistanceMap(cornerIds[i]))
	}

	center := findCenter(distanceMaps)

	fmt.Printf("ans is %d\n", center)

}
