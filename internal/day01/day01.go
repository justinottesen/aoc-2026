package day01

import (
	"bufio"
	"cmp"
	"errors"
	"io"
	"maps"
	"slices"
	"strconv"
)

func Part1(input io.Reader) (string, error) {
	return solution(input, func(a, b int) int { return cmp.Compare(b, a) })
}

func Part2(input io.Reader) (string, error) {
	return solution(input, cmp.Compare[int])
}

func solution(input io.Reader, compare func(a, b int) int) (string, error) {
	scanner := bufio.NewScanner(input)

	counts := make(map[int]int)
	for scanner.Scan() {
		line := scanner.Text()
		value, err := strconv.Atoi(line)
		if err != nil {
			return "", err
		}
		counts[value]++
	}

	sorted := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return compare(counts[a], counts[b])
	})

	if len(sorted) < 3 {
		return "", errors.New("Not enough unique values")
	}
	return strconv.Itoa(sorted[0] * sorted[1] * sorted[2]), nil
}
