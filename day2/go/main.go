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

func findInvalidIds(start int, stop int) int {
	sum := 0
	for i := start; i <= stop; i++ {
		if isInvalidId(i) {
			sum += i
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

	sum_id := 0

	for i := range ranges {
		r, e := extractRange(ranges[i])
		check(e)

		fmt.Printf("Start: %d - Stop %d\n", r.Start, r.Stop)

		sum_id += findInvalidIds(r.Start, r.Stop)
	}
	fmt.Printf("final sum: %d\n", sum_id)
}
