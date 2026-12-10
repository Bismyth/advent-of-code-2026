package main

import (
	"fmt"
	"os"
	"strings"
)

const blank = '?'

func pad(s []rune, size int) []rune {
	if rem := len(s) % size; rem != 0 {
		s = append(s[:len(s):len(s)], []rune(strings.Repeat(string(blank), size-rem))...)
	}
	return s
}

func tryBlockSize(s []rune, size int) (result []rune, ok bool) {
	s = pad(s, size)
	result = make([]rune, size)
	for i := range result {
		result[i] = blank
	}

	for start := 0; start < len(s); start += size {
		end := start + size
		if end > len(s) {
			end = len(s)
		}
		for col, r := range s[start:end] {
			if r == blank {
				continue
			}
			if result[col] != blank && result[col] != r {
				return nil, false
			}
			result[col] = r
		}
	}
	return result, true
}

func findFirstFit(s string) (size int) {
	runes := []rune(s)
	for size = 1; size <= len(runes); size++ {
		if _, ok := tryBlockSize(runes, size); ok {
			return size
		}
	}
	return 0
}

func main() {

	dat, err := os.ReadFile("./day-04-input.txt")
	if err != nil {
		return
	}
	// output := 0

	fmt.Println(findFirstFit(strings.ReplaceAll(string(dat), "\n", "")))

	// for _, l := range strings.Split(string(dat), "\n") {
	// 	output += findFirstFit(l)
	// }

	// fmt.Println(output)
}
