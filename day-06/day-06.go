package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func readConnections(d []byte) map[int][]int {
	lines := strings.Split(string(d), "\n")
	output := make(map[int][]int)
	for _, l := range lines {
		h := strings.Split(l, "-")
		header, _ := strconv.Atoi(h[0])

		c := strings.Split(h[1], ",")
		connections := make([]int, len(c))
		for x, i := range c {
			v, _ := strconv.Atoi(i)
			connections[x] = v
		}
		output[header] = append(output[header], connections...)

		for _, c := range connections {
			output[c] = append(output[c], header)
		}
	}
	return output
}

func findCorner(c map[int][]int) int {
	for k, v := range c {
		if len(v) == 2 {
			return k
		}
	}
	return -1
}

func findCommonPoint(a1, a2 []int, ignore int) int {
	for _, p1 := range a1 {
		if p1 == ignore {
			continue
		}
		for _, p2 := range a2 {
			if p2 == ignore {
				continue
			}
			if p1 == p2 {
				return p1
			}
		}
	}
	return -1
}

func hasNeighbour(neighbours []int, n int) bool {
	for _, x := range neighbours {
		if x == n {
			return true
		}
	}
	return false
}

func constructGrid(connections map[int][]int) [][]int {
	squareSize := int(math.Sqrt(float64(len(connections))))
	grid := make([][]int, squareSize)
	corner := findCorner(connections)
	previous := -1
	next := corner
	firstRow := []int{next}
	for len(firstRow) < squareSize {
		for _, e := range connections[next] {
			if e == previous {
				continue
			}
			if len(connections[e]) == 3 || len(connections[e]) == 2 {
				firstRow = append(firstRow, e)
				previous = next
				next = e
				break
			}
		}
	}

	nextRowStart := -1
	if connections[corner][0] == firstRow[1] {
		nextRowStart = connections[corner][1]
	} else {
		nextRowStart = connections[corner][0]
	}
	grid[0] = firstRow
	previousRow := firstRow
	x := 1
	previous = -1
	for x < squareSize {
		next := -1
		row := []int{nextRowStart}
		for _, c := range connections[nextRowStart] {
			if c == previousRow[0] {
				continue
			}
			if len(connections[c]) == 4 || x == squareSize-1 {
				next = c
			}
			if len(connections[c]) <= 3 {
				nextRowStart = c
			}
		}
		row = append(row, next)
		for i := 2; i < squareSize; i++ {
			for _, e := range connections[next] {
				if e == previous {
					continue
				}
				if previousRow[i-1] != e && hasNeighbour(connections[e], previousRow[i]) {
					row = append(row, e)
					previous = next
					next = e

				}
			}
		}
		grid[x] = row
		previousRow = row
		x += 1
	}

	return grid

}

func findCoord(g [][]int, p int) [2]int {
	for i, l := range g {
		for j, v := range l {
			if v == p {
				return [2]int{i, j}
			}
		}
	}
	return [2]int{-1, -1}
}

var xforms = [8]func([2]int) [2]int{
	func(p [2]int) [2]int { return [2]int{p[0], p[1]} },
	func(p [2]int) [2]int { return [2]int{p[1], -p[0]} },
	func(p [2]int) [2]int { return [2]int{-p[0], -p[1]} },
	func(p [2]int) [2]int { return [2]int{-p[1], p[0]} },
	func(p [2]int) [2]int { return [2]int{-p[0], p[1]} },
	func(p [2]int) [2]int { return [2]int{p[0], -p[1]} },
	func(p [2]int) [2]int { return [2]int{p[1], p[0]} },
	func(p [2]int) [2]int { return [2]int{-p[1], -p[0]} },
}

// Fit an affine transform from exactly 3 calibration points (Cramer's rule).
func Fit(grid, truth [3][2]int) func([2]int) [2]int {
	var found func([2]int) [2]int
	matches := 0
	for _, f := range xforms {
		r0 := f(grid[0])
		off := [2]int{truth[0][0] - r0[0], truth[0][1] - r0[1]}
		ok := true
		for i := range grid {
			r := f(grid[i])
			if ([2]int{r[0] + off[0], r[1] + off[1]}) != truth[i] {
				ok = false
				break
			}
		}
		if ok {
			matches++
			if found == nil {
				f := f
				found = func(p [2]int) [2]int {
					r := f(p)
					return [2]int{r[0] + off[0], r[1] + off[1]}
				}
			}
		}
	}
	return found
}

func main() {
	dat, _ := os.ReadFile("./day-06-input.txt")

	connections := readConnections(dat)

	g := constructGrid(connections)

	knownCoords := [3][2]int{[2]int{47, 30}, [2]int{29, 59}, [2]int{56, 35}}
	// knownCoords := [3][2]int{[2]int{11, 20}, [2]int{10, 22}, [2]int{12, 20}}

	relative := [3][2]int{}
	for i, _ := range knownCoords {
		relative[i] = findCoord(g, i+1)
	}
	convert := Fit(relative, knownCoords)
	fmt.Println(convert(findCoord(g, 2026)))
	// x := 0
	// for x < jumps {

	// 	points := connections[currentPoint]

	// 	toLookAt := []int{}
	// 	for _, p := range points {
	// 		seen := false
	// 		for _, x := range seenPrevious {
	// 			if p == x {
	// 				seen = true
	// 				break
	// 			}
	// 		}
	// 		if !seen {
	// 			toLookAt = append(toLookAt, p)
	// 		}
	// 	}
	// 	seenPrevious = toLookAt
	// 	currentPoint = findCommonPoint(connections[toLookAt[0]], connections[toLookAt[1]], currentPoint)
	// 	x += 1
	// }
}
