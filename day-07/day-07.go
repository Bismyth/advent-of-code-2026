package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getInstructions(i []byte) map[string]string {
	lines := strings.Split(string(i), "\n")

	output := make(map[string]string)
	for _, l := range lines {
		info := strings.Split(l, " is ")
		output[info[0]] = info[1]
	}
	return output
}

func find(t string, instructions map[string]string, coords map[string][]int) [2]int {
	if len(coords[t]) == 2 {
		return [2]int(coords[t])
	}

	instruction := instructions[t]

	if strings.Contains(instruction, "at") {
		co := strings.Split(instruction, "at ")[1]
		numStr := strings.Split(co, ",")
		a, _ := strconv.Atoi(numStr[0])
		b, _ := strconv.Atoi(numStr[1])
		coords[t] = []int{a, b}
		return [2]int{a, b}
	}

	if strings.Contains(instruction, "from") {
		co := strings.Split(instruction, " from ")

		target := co[1]
		numStr := strings.Split(co[0], ",")
		a, _ := strconv.Atoi(numStr[0])
		b, _ := strconv.Atoi(numStr[1])

		p := find(target, instructions, coords)

		coords[t] = []int{p[0] + a, p[1] + b}
		return [2]int{p[0] + a, p[1] + b}
	}

	if strings.Contains(instruction, "between") {
		co := strings.Split(instruction, "between ")[1]
		points := strings.Split(co, " and ")

		coord1 := find(points[0], instructions, coords)
		coord2 := find(points[1], instructions, coords)

		x := (coord1[0] + coord2[0]) / 2
		y := (coord1[1] + coord2[1]) / 2
		coords[t] = []int{x, y}
		return [2]int{x, y}
	}

	return [2]int{0, 0}
}

func main() {
	dat, _ := os.ReadFile("./day-07-input.txt")
	instructions := getInstructions(dat)
	foundCoords := make(map[string][]int)
	fmt.Println(find("X", instructions, foundCoords))
}
