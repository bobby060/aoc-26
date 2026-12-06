package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
)

const Filename = "input.txt"

func rotate(curPos *int, line *string) int {
	// Split on delim
	// items := strings.Split(*line, ",")

	direction := (*line)[0]

	distance, _ := strconv.Atoi((*line)[1:])

	switch direction {
	case 'L':
		if *curPos == 0 {
			*curPos = (*curPos - distance + 100) % 100
			return 0
		}

		*curPos = *curPos - distance
		if *curPos <= 0 {
			var numTimesPast = math.Floor(-float64(*curPos/100)) + 1
			*curPos = (*curPos%100 + 100) % 100
			return int(numTimesPast)
		}
	case 'R':
		*curPos = (*curPos + distance)
		if *curPos > 99 {
			var numTimesPast = math.Floor(-float64(*curPos / 100))
			*curPos = *curPos % 100
			return int(numTimesPast)
		}

	}

	return 0

}

func main() {
	file, ferr := os.Open(Filename)

	if ferr != nil {
		panic(ferr)
	}

	scanner := bufio.NewScanner(file)

	var counts map[int]int
	counts = make(map[int]int)

	// Parse each line
	for scanner.Scan() {
		line := scanner.Text()
		// Create map with value counts
		id, _ := strconv.Atoi(line)

		// Add if not in map, increment if there
		_, exists := counts[id]

		if exists {
			counts[id] += 1
		} else {
			counts[id] = 1
		}
	}

	var counts_list []int

	for _, v := range counts {
		counts_list = append(counts_list, v)
	}

	// swap map
	swappedCounts := make(map[int][]int)

	for k, v := range counts {
	       swappedCounts[v] = append(swappedCounts[v], k)
	}

	slices.Sort(counts_list)
	// slices.Reverse(counts_list)
	fmt.Println(counts_list)

	topKeys := counts_list[:3]
	fmt.Println(topKeys)

	uniqueKeys := make(map[int]bool)
	for key := range topKeys{
		fmt.Println(topKeys[key])
		uniqueKeys[topKeys[key]] = true
	}

	fmt.Println(uniqueKeys)

	total := 1

	for k, _ := range uniqueKeys {
		fmt.Println(swappedCounts[k])
		for i := range swappedCounts[k] {
			fmt.Println(swappedCounts[k][i])
			total = total * swappedCounts[k][i]
		}
	}

	// Find top 3

	fmt.Printf("ans is %d\n", total)

}
