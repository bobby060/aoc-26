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

func isValid(x int, y int) bool {
	sideLen := math.Sqrt(float64(len(allNodes)))
	sideLenInt := int(sideLen)

	return (x >= 0 && x < sideLenInt) && (y >= 0 && y < sideLenInt)
}

func placeTwo(gridPtr *[][]int, nX1 int, nY1 int, nX2 int, nY2 int, id int) (int, int) {

	grid := *gridPtr

	canX1 := min(nX1, nX2)
	canY1 := max(nY1, nY2)

	canX2 := max(nX1, nX2)
	canY2 := max(nY1, nY2)

	if grid[canX1][canY1] == -1 {
		grid[canX1][canY1] = id
		return canX1, canY1
	} else if grid[canX1][canY1] == -1 {
		grid[canX2][canY2] = id
		return canX2, canY2
	}

	panic("shouldn't reach here either")

}

func placeOne(grid *[][]int, neighborX int, neighborY int, id int) (int, int) {
	targetX := 0
	targetY := 0

	Grid := *grid

	// N
	targetX = neighborX + 1
	targetY = neighborY
	if isValid(targetX, targetY) && Grid[targetX][targetY] == -1 {
		goto exit
	}
	// S
	targetX = neighborX - 1
	targetY = neighborY
	if isValid(targetX, targetY) && Grid[targetX][targetY] == -1 {
		goto exit
	}
	// E
	targetX = neighborX
	targetY = neighborY + 1
	if isValid(targetX, targetY) && Grid[targetX][targetY] == -1 {
		goto exit
	}

	// W
	targetX = neighborX
	targetY = neighborY - 1
	if isValid(targetX, targetY) && Grid[targetX][targetY] == -1 {
		goto exit
	}

	fmt.Printf("id: %d x %d y %d", id, neighborX, neighborY)
	fmt.Println(Grid)

	panic("shouldn't reach here")

exit:
	Grid[targetX][targetY] = id
	return targetX, targetY
}

type Coord struct {
	x int
	y int
}

func fillMap(cornerId int) *[][]int {
	// grid is square, so find size

	sideLen := math.Sqrt(float64(len(allNodes)))
	fmt.Println(sideLen)
	sideLenInt := int(sideLen)

	var grid = make([][]int, sideLenInt)

	for i := range grid {
		grid[i] = make([]int, sideLenInt)
	}

	// Fill with -1
	for i := 0; i < sideLenInt; i++ {
		for j := 0; j < sideLenInt; j++ {
			grid[i][j] = -1
		}
	}

	grid[0][0] = cornerId

	placed := make(map[int]Coord)
	placed[cornerId] = Coord{0, 0}

	// List of next nodes to place in this round
	thisRound := allNodes[cornerId]

	// Will be placed in next round
	nextRound := make(map[int]bool)

	for {
		// Pop next node to place of queue
		next := -1
		fmt.Println(thisRound)
		for len(thisRound) > 0 {
			next = thisRound[0]
			thisRound = thisRound[1:]

			neighbors := allNodes[next]
			placedNeighbors := make([]int, 0)

			fmt.Printf("id: %d, neighbors: %v\n", next, neighbors)

			for n := range neighbors {
				neighbor := neighbors[n]
				if _, exists := placed[neighbor]; exists {
					placedNeighbors = append(placedNeighbors, neighbor)
				}
			}

			if len(placedNeighbors) > 2 {
				x, y := placeTwo(&grid, placed[placedNeighbors[0]].x, placed[placedNeighbors[0]].y, placed[placedNeighbors[1]].x, placed[placedNeighbors[1]].y, next)
				placed[next] = Coord{x, y}
			} else if len(placedNeighbors) > 0 && isEdge(placed[placedNeighbors[0]].x, placed[placedNeighbors[0]].y) {
				x, y := placeOne(&grid, placed[placedNeighbors[0]].x, placed[placedNeighbors[0]].y, next)
				placed[next] = Coord{x, y}
			} else {
				// Not one or 0 neighbors, try again
				// fmt.Printf("skipping %d for now \n", next)
				thisRound = append(thisRound, next)
				continue
			}

			// We placed, append unplaced neighbors
			for n := range neighbors {
				neighbor := neighbors[n]
				_, exists := placed[neighbor]
				if !exists {
					fmt.Printf("appending %d\n", neighbor)
					nextRound[neighbor] = true
				}
			}
		}
		for k, _ := range nextRound {
			thisRound = append(thisRound, k)
		}

		clear(nextRound)

		if len(thisRound) == 0 {
			print("Done creating grid\n")
			return &grid
		}
		print("Finished round")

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

	// fmt.Println(allNodes)

	distanceMaps := make([]*map[int]int, 0)

	cornerIds := findCorners()

	for i := range cornerIds {
		distanceMaps = append(distanceMaps, createDistanceMap(cornerIds[i]))
	}

	center := findCenter(distanceMaps)

	grid := fillMap(cornerIds[0])

	fmt.Println(grid)

	fmt.Printf("ans is %d\n", center)

}
