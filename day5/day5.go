package main

import (
	"bufio"
	"fmt"
	"strings"

	//"math"
	"os"
	//"slices"
	"strconv"
)

const Filename = "input.txt"

func Mul(curValue int, operand int) int {
	return curValue * operand
}

func Replace(curValue int, from int, to int) int {
	curString := strconv.Itoa(curValue)
	newString := strings.ReplaceAll(curString, strconv.Itoa(from), strconv.Itoa(to))
	newNum, _ := strconv.Atoi(newString)
	return newNum
}

func Divide(curValue int, operand int) int {
	return curValue / operand
}

func Backspace(curValue int) int {
	if curValue == 0 {
		return 0
	}

	curString := strconv.Itoa(curValue)

	if len(curString) == 1 {
		return 0
	}

	newString := curString[:len(curString)-1]
	newNum, _ := strconv.Atoi(newString)
	return newNum
}

func Oct(curValue int) int {
	newString := fmt.Sprintf("%o", curValue)
	newNum, _ := strconv.Atoi(newString)
	return newNum
}

func Append(curValue int, operand int) int {

	// Base case for blank screen
	if curValue == 0 {
		return operand
	}

	newString := strconv.Itoa(curValue) + strconv.Itoa(operand)
	newNum, _ := strconv.Atoi(newString)
	return newNum
}

// parseAction takes an action string in and current value
// of button series and returns the result of applying that action
func parseAction(action string, curValue int) (int, bool) {

	// Clean []
	actionClean := action[1 : len(action)-1]

	value := 0
	switch actionClean {
	case "1->9":
		value = Replace(curValue, 1, 9)
	case "*7":
		value = Mul(curValue, 7)
	case "oct":
		value = Oct(curValue)
	case "0->9":
		value = Replace(curValue, 0, 9)
	case "bksp":
		value = Backspace(curValue)
	case "*9":
		value = Mul(curValue, 9)
	case "/2":
		value = Divide(curValue, 2)
	case "6":
		value = Append(curValue, 6)
	case "3":
		value = Append(curValue, 3)

	}
	// fmt.Printf("Action: %v, before: %d, after: %d\n", action, curValue, value)

	// Check if more than 4 digits
	curString := strconv.Itoa(value)
	if len(curString) > 4 || curValue == value {
		return curValue, true
	}

	return value, false
}

var uniqueNumbers = make(map[int]bool, 0)

func recurseButton(curValue int, buttons *[]string) {

	for i := 0; i < len(*buttons); i++ {

		firstValue, done := parseAction((*buttons)[i], curValue)

		uniqueNumbers[firstValue] = true
		if !done {
			recurseButton(firstValue, buttons)
		}

	}
}

func main() {
	file, ferr := os.Open(Filename)

	if ferr != nil {
		panic(ferr)
	}

	scanner := bufio.NewScanner(file)

	// Parse each line
	for scanner.Scan() {
		line := scanner.Text()

		buttons := strings.Split(line, " ")

		recurseButton(0, &buttons)
	}

	// sum unique numbers
	sum := 0
	for k, _ := range uniqueNumbers {
		sum += k
	}

	fmt.Printf("ans is %d\n", sum)

}
