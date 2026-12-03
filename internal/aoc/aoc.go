package aoc

import (
	"io"
	"os"
)

type Solver func(io.Reader) (string, error)

func Run(input string, solver Solver) (string, error) {
	file, err := os.Open(input)
	if err != nil {
		return "", err
	}
	defer file.Close()

	solution, err := solver(file)
	if err != nil {
		return "", err
	}

	return solution, nil
}
