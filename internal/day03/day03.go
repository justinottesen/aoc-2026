package day03

import (
	"bufio"
	"io"
	"strconv"
)

func Part1(input io.Reader) (string, error) {
	scanner := bufio.NewScanner(input)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	squares := 0
	for i := 0; i < len(lines); i++ {
		for j := 0; j < len(lines[i]); j++ {
			if lines[i][j] != '#' {
				continue
			}
			for s := 1; i+s < len(lines) && j+s < len(lines[i]); s++ {
				if lines[i+s][j] == '#' && lines[i][j+s] == '#' && lines[i+s][j+s] == '#' {
					squares++
				}
			}
		}
	}

	return strconv.Itoa(squares), nil
}

func Part2(input io.Reader) (string, error) {
	scanner := bufio.NewScanner(input)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	squares := 0
	for i := 0; i < len(lines); i++ {
		for j := 0; j < len(lines[i]); j++ {
			for s := 1; i+s < len(lines) && j+s < len(lines[i]); s++ {
				for r := 0; r < s; r++ {
					if lines[i+r][j] == '#' && lines[i+s][j+r] == '#' && lines[i][j+s-r] == '#' && lines[i+s-r][j+s] == '#' {
						squares++
					}
				}
			}
		}
	}

	return strconv.Itoa(squares), nil
}
