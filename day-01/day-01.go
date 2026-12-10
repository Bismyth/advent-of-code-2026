package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func iter(lines []string) int {

	numbers := make(map[int]int)
	for _, l := range lines {
		n, err := strconv.Atoi(l)
		if err != nil {
			fmt.Printf("bad number: %s\n", l[1:])
			return -1
		}

		if numbers[n] > 0 {
			numbers[n] += 1
		} else {
			numbers[n] = 1
		}
	}

	num := []int{}
	for i, _ := range numbers {
		num = append(num, i)
	}

	slices.SortFunc(num, func(a, b int) int {
		if c := cmp.Compare(numbers[a], numbers[b]); c != 0 {
			return c
		}
		return cmp.Compare(b, a)
	})

	ans := 1
	for _, x := range num[:3] {
		fmt.Println(x)
		ans *= x
	}

	return ans
}

func main() {
	dat, err := os.ReadFile("./day-01-input.txt")

	if err != nil {
		panic(err)
	}

	lines := strings.Split(string(dat), "\n")

	fmt.Println(iter(lines))
}
