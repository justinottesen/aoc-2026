package day08

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
)

func Part1(input io.Reader) (string, error) {
	return solution(input, 0)
}

func Part2(input io.Reader) (string, error) {
	return solution(input, 100000000000000)
}

func solution(input io.Reader, offset int) (string, error) {
	var seed string
	var start, length int

	n, err := fmt.Fscanf(input, "Seed: %s\nPassword start: %d\nPassword length: %d", &seed, &start, &length)
	if err != nil {
		return "", err
	} else if n != 3 {
		return "", errors.New("Unable to process input")
	}

	first, end := offset+start-1, offset+start-1+length

	steps := 0
	for n := len(seed); n < end; n += steps {
		steps++
	}
	keep := 2 * steps

	value := make([]byte, 0, max(keep, len(seed)))
	value = append(value, seed...)

	out := make([]byte, length)
	if first < len(seed) {
		copy(out, seed[first:])
	}

	total := len(seed)
	for i := 1; total < end; i++ {
		inWindow := total+i > first
		if inWindow || len(value) < keep {
			ext := bytes.Clone(value[i-1 : i+(i-1)])
			slices.Reverse(ext)
			if inWindow {
				lo, hi := max(total, first), min(total+i, end)
				copy(out[lo-first:], ext[lo-total:hi-total])
			}
			if room := keep - len(value); room > 0 {
				value = append(value, ext[:min(room, len(ext))]...)
			}
		}
		total += i
	}

	return string(out), nil
}
