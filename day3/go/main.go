package main

import (
	"bufio"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func timeTrack(start time.Time, name string) {
	elapsed := time.Since(start)
	log.Printf("%s took %s", name, elapsed)
}

func parseLineV1(line string) int {
	max_jolt := 0

	current_jolt := 0

	for i := 1; i < len(line)+1; i++ {
		num1, err := strconv.Atoi(line[i-1 : i])
		check(err)

		for j := i + 1; j < len(line)+1; j++ {
			num2, err := strconv.Atoi(line[j-1 : j])
			check(err)

			// compute the jolt
			current_jolt = num1*10 + num2

			if current_jolt > max_jolt {
				max_jolt = current_jolt
			}

		}

	}

	return max_jolt
}

func parseLineV2(line string) int {
	// greedy solution

	// take out the number that lower the less the string,
	// and repeat until we get a 12-length string

	current_line := line

	for len(current_line) > 12 {
		// surprise! the line is long enough to not fit in a 64 uint, yikes
		max_jolt := new(big.Int)

		for i := 0; i < len(current_line); i++ {
			current_jolt := new(big.Int)

			_, ok := current_jolt.SetString(current_line[0:i]+current_line[i+1:], 10)
			if !ok {
				panic("number not valid")
			}

			if current_jolt.Cmp(max_jolt) > 0 {
				max_jolt = current_jolt
			}
		}
		current_line = max_jolt.String()
	}

	// should be little enough to be handled by atoi
	jolt, err := strconv.Atoi(current_line)
	check(err)

	return jolt
}

func main() {
	fmt.Println("=================================")
	fmt.Println("== Advent of Code 2025 - Day 3 ==")
	fmt.Println("=================================")

	path := filepath.Join("../input.txt")

	f, err := os.Open(path)
	check(err)
	defer f.Close()
	defer timeTrack(time.Now(), "computing jolts")
	scanner := bufio.NewScanner(f)

	jolts := 0
	for scanner.Scan() {
		line := scanner.Text()
		// jolts += parseLineV1(line)
		jolts += parseLineV2(line)
	}

	log.Printf("Total Jolts: %d\n", jolts)
}
