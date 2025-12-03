package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

type Range struct {
	Start int
	Stop  int
}

func extractRange(line string) (Range, error) {
	string_arr := strings.Split(line, "-")

	start, err := strconv.Atoi(string_arr[0])
	if err != nil {
		return Range{}, fmt.Errorf("not a valid number: %s", string_arr[0])
	}

	stop, err := strconv.Atoi(string_arr[1])
	if err != nil {
		return Range{}, fmt.Errorf("not a valid number: %s", string_arr[1])
	}

	return Range{
		Start: start,
		Stop:  stop,
	}, nil
}

func isInvalidId(id int) bool {
	s_id := strconv.Itoa(id)

	if len(s_id)%2 == 0 {
		if s_id[0:(len(s_id)/2)] == s_id[(len(s_id)/2):] {
			return true
		}
	}

	return false
}

func isInvalidIdv2(id int) bool {
	s_id := strconv.Itoa(id)

	length := len(s_id)
	for size := 1; size <= length/2; size++ {
		if length%size == 0 {
			pattern := s_id[:size]
			repeated := strings.Repeat(pattern, length/size)
			if repeated == s_id {
				return true
			}
		}
	}
	return false
}

func findInvalidIds(start int, stop int, v2 bool) int {
	sum := 0
	for i := start; i <= stop; i++ {
		if v2 {
			if isInvalidIdv2(i) {
				sum += i
			}
		} else {
			if isInvalidId(i) {
				sum += i
			}
		}

	}
	return sum
}

func main() {
	fmt.Println("=================================")
	fmt.Println("== Advent of Code 2025 - Day 2 ==")
	fmt.Println("=================================")

	path := filepath.Join("../input.txt")

	f, err := os.Open(path)
	check(err)
	defer f.Close()

	scanner := bufio.NewScanner(f)

	scanner.Scan()
	line := scanner.Text()

	ranges := strings.Split(line, ",")

	sum_id_v1 := 0
	sum_id_v2 := 0

	for i := range ranges {
		r, e := extractRange(ranges[i])
		check(e)
		sum_id_v1 += findInvalidIds(r.Start, r.Stop, false)
		sum_id_v2 += findInvalidIds(r.Start, r.Stop, true)
	}
	fmt.Printf("Final sum part 1: %d\n", sum_id_v1)
	fmt.Printf("Final sum part 2: %d\n", sum_id_v2)
}
