package day04

import (
	"bufio"
	"errors"
	"io"
	"slices"
	"strconv"
)

func Part1(input io.Reader) (string, error) {
	total := 0

	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		if count, err := minInstructions(scanner.Bytes()); err != nil {
			return "", err
		} else {
			total += count
		}
	}

	return strconv.Itoa(total), nil
}

func Part2(input io.Reader) (string, error) {
	var full []byte
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		full = append(full, scanner.Bytes()...)
	}

	if total, err := minInstructions(full); err != nil {
		return "", err
	} else {
		return strconv.Itoa(total), nil
	}
}

func minInstructions(line []byte) (int, error) {
	for i := range line {
		instructions := slices.Clone(line[:i+1])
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
			return len(instructions), nil
		}
	}
	return 0, errors.New("Did not terminate somehow")
}
