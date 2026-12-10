package main

import (
	"fmt"
	"os"
	"strings"
)

func getGrid(i []byte) [][]bool {
	lines := strings.Split(string(i), "\n")
	output := make([][]bool, len(lines))

	for i, l := range lines {
		row := make([]bool, len(l))
		for y, c := range l {
			row[y] = c == '#'
		}
		output[i] = row
	}

	return output
}

func main() {
	dat, _ := os.ReadFile("./day-03-input.txt")
	g := getGrid(dat)

	count := 0
	for i, r := range g {
		for y, _ := range r {
			for x := 1; x < (len(g) - y); x++ {
				if i+x >= len(g) {
					continue
				}
				if g[i][y] && g[i+x][y] && g[i+x][y+x] && g[i][y+x] {
					count += 1
				}

				for s := 1; s < x; s++ {
					if g[i+s][y] && g[i+x][y+s] && g[i+x-s][y+x] && g[i][y+x-s] {
						count += 1
					}
				}

			}
		}
	}
	fmt.Println(count)
}
