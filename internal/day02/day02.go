package day02

import (
	"bufio"
	"errors"
	"io"
	"strconv"
)

var sequence = []rune("roygbv")

func Part1(input io.Reader) (string, error) {

	index := 0

	reader := bufio.NewReader(input)
	for {
		r, _, err := reader.ReadRune()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return "", err
		}
		index++
		for sequence[index%len(sequence)] != r {
			index++
		}
	}

	return strconv.Itoa(index), nil
}

func Part2(input io.Reader) (string, error) {
	counts := make(map[rune]int)

	reader := bufio.NewReader(input)
	for {
		r, _, err := reader.ReadRune()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return "", err
		}
		counts[r]++
	}

	index := 0
	for len(counts) > 0 {
		var cand rune
		var candCount int
		best := -1
		for r, count := range counts {
			dist := 1
			for sequence[(index+dist)%len(sequence)] != r {
				dist++
			}
			if dist > best {
				cand = r
				candCount = count
				best = dist
			}
		}

		index += best

		if candCount == 1 {
			delete(counts, cand)
		} else {
			counts[cand]--
		}
	}

	return strconv.Itoa(index), nil
}
