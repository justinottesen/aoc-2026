package day04

import (
	"bufio"
	"io"
	"slices"
	"strconv"
)

func Part1(input io.Reader) (string, error) {
	total := 0

	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		line := scanner.Bytes()
		var instructions []byte
		for i := range line {
			instructions = slices.Clone(line[:i+1])
			valid := true
			for j := i + 1; j < len(line); j++ {
				if line[j] == '?' || instructions[j%(i+1)] == line[j] {
					continue
				}
				if instructions[j%(i+1)] == '?' {
					instructions[j%(i+1)] = line[j]
					continue
				}
				valid = false
				break
			}
			if valid {
				break
			}
		}

		total += len(instructions)
	}

	return strconv.Itoa(total), nil
}
