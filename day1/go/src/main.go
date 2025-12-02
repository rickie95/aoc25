package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

type Instruction struct {
	Direction string // "L" o "R"
	Steps     int
}

func parseLine(line string) (Instruction, error) {
	if len(line) < 2 {
		return Instruction{}, fmt.Errorf("linea troppo corta: %s", line)
	}

	dir := string(line[0])
	numStr := line[1:]

	steps, err := strconv.Atoi(numStr)
	if err != nil {
		return Instruction{}, fmt.Errorf("numero non valido: %s", numStr)
	}

	return Instruction{
		Direction: dir,
		Steps:     steps,
	}, nil
}

func main() {
	fmt.Println("=================================")
	fmt.Println("== Advent of Code 2025 - Day 1 ==")
	fmt.Println("=================================")

	path := filepath.Join("../../input.txt")

	f, err := os.Open(path)
	check(err)
	defer f.Close()

	position := 50
	number_of_zeros := 0

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := scanner.Text()
		instr, err := parseLine(line)
		if err != nil {
			fmt.Println("Errore:", err)
			continue
		}

		number_of_zeros += int(instr.Steps / 100)

		if instr.Direction == "L" {
			instr.Steps = -instr.Steps
		}

		if position < 0 || position >= 100 {
			number_of_zeros += 1
		}

		position = (position + instr.Steps) % 100

		if position == 0 {
			number_of_zeros += 1
		}

		fmt.Printf("%s => Direction: %s, Steps: %d, Pos: %d, Zeros: %d\n", line, instr.Direction, instr.Steps, position, number_of_zeros)
	}
	fmt.Printf("Number of zeros: %d\n", number_of_zeros)
}
