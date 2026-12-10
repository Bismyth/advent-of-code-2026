package main

import (
	"fmt"
	"os"
)

var order map[rune]int = map[rune]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func jump(s rune, d rune) int {
	a := order[s]
	b := order[d]

	c := b - a
	if c < 0 {
		c = 6 + c
	}

	if c == 0 {
		return 6
	}
	return c
}

func longPath(s string) int {
	all := make(map[rune]int)

	for _, x := range s {
		if all[x] < 1 {
			all[x] = 1
		} else {
			all[x] += 1
		}
	}
	fmt.Println(all)
	o := []rune{'r', 'v', 'b', 'g', 'y', 'o'}
	path := 1
	for _, k := range o {
		if all[k] == 0 {
			path -= 1
		} else {
			path += 5 + (6 * (all[k] - 1))
		}
	}

	return path
}

func main() {

	dat, err := os.ReadFile("./day-02-input.txt")
	if err != nil {
		return
	}

	// pos := 'r'
	// t := 0
	// for _, x := range string(dat) {
	// 	a := jump(pos, x)
	// 	t += a
	// 	pos = x
	// }

	fmt.Println(longPath(string(dat)))
}
