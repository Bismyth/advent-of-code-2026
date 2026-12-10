package main

import (
	"fmt"
	"strconv"
	"strings"
)

func setFromDecimal(s string) (int64, error) {
	if s == "" {
		s = "0"
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	return int64(v), nil
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func Press(v int64, button string) (int64, error) {
	b := strings.TrimSpace(button)
	if !strings.HasPrefix(b, "[") || !strings.HasSuffix(b, "]") {
		return 0, fmt.Errorf("malformed button %q", button)
	}
	b = b[1 : len(b)-1]

	switch {
	case b == "oct":

		return setFromDecimal(strconv.FormatInt(v, 8))

	case b == "bksp":
		s := strconv.Itoa(int(v))
		if len(s) <= 1 {
			return 0, nil
		}
		return setFromDecimal(s[:len(s)-1])

	case strings.HasPrefix(b, "*"):
		a, err := strconv.Atoi(b[1:])
		if err != nil {
			return 0, err
		}
		return v * int64(a), nil

	case strings.HasPrefix(b, "/"):
		a, err := strconv.Atoi(b[1:])
		if err != nil {
			return 0, fmt.Errorf("bad divisor in %q", button)
		}
		if a == 0 {
			return 0, fmt.Errorf("division by zero in %q", button)
		}
		return v / int64(a), nil

	case strings.Contains(b, "->"):
		parts := strings.SplitN(b, "->", 2)
		from, to := parts[0], parts[1]
		if !isDigits(from) || !isDigits(to) {
			return 0, fmt.Errorf("bad replacement in %q", button)
		}
		return setFromDecimal(strings.ReplaceAll(strconv.Itoa(int(v)), from, to))

	case isDigits(b):
		if v == 0 {
			return setFromDecimal(b)
		}
		a, err := strconv.Atoi(b)
		if err != nil {
			return 0, err
		}
		return v*10 + int64(a), nil
	}

	return 0, fmt.Errorf("unknown button %q", button)
}

func mapSize(m map[int64]bool) int {
	s := 0
	for range m {
		s += 1
	}
	return s
}

var nums = make(map[int64]bool)
var is = strings.Split("", " ")

func search(v int64) {
	for _, i := range is {
		n, _ := Press(v, i)
		if n >= int64(10000) {
			continue
		}
		// if nums[n] {
		// 	continue
		// }
		if n == v {
			continue
		}
		nums[n] = true
		search(n)
	}
}

func main() {
	// i := "[*9] [oct] [1->9] [bksp] [/2] [9] [0->6] [4] [*5]"

	// // i := "[9] [*9] [/2] [1->9] [oct] [bksp]"

	// is := strings.Split(i, " ")

	// newNums := make(map[int64]bool)

	// newNums[0] = true
	// for mapSize(newNums) > 0 {
	// 	newNewNums := make(map[int64]bool)
	// 	for v, _ := range newNums {
	// 		for _, s := range is {
	// 			l, _ := Press(v, s)
	// 			if l < int64(10000) && !nums[l] {
	// 				newNewNums[l] = true
	// 			}
	// 			nums[v] = true
	// 		}
	// 	}
	// 	newNums = newNewNums
	// }

	search(0)

	sum := int64(0)
	for x, _ := range nums {
		sum += x
	}
	fmt.Println(sum)
}
