package day06

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

type Graph map[int]map[int]struct{}

func Part1(input io.Reader) (string, error) {
	return solution(input, false)
}

func Part2(input io.Reader) (string, error) {
	return solution(input, true)
}

func solution(input io.Reader, part2 bool) (string, error) {
	scanner := bufio.NewScanner(input)

	graph := make(Graph)
	for scanner.Scan() {
		line := scanner.Text()
		nodeStr, edgesStr, found := strings.Cut(line, "-")
		if !found {
			return "", fmt.Errorf("Line %s missing '-'", line)
		}
		edgesStrSlice := strings.Split(edgesStr, ",")

		node, err := strconv.Atoi(nodeStr)
		if !found {
			return "", err
		}

		for _, s := range edgesStrSlice {
			edge, err := strconv.Atoi(s)
			if err != nil {
				return "", err
			}

			update := func(src int, dst int) {
				entry, ok := graph[src]
				if !ok {
					graph[src] = make(map[int]struct{})
					entry = graph[src]
				}

				entry[dst] = struct{}{}
			}
			update(node, edge)
			update(edge, node)
		}
	}

	corners := []int{}
	edges := []int{}
	middle := []int{}
	for k, v := range graph {
		switch len(v) {
		case 2:
			corners = append(corners, k)
		case 3:
			edges = append(edges, k)
		case 4:
			middle = append(middle, k)
		}
	}

	size := len(edges)/4 + 2
	grid := make([][]int, size)
	for i := range grid {
		grid[i] = make([]int, size)
	}

	grid[0][0] = corners[0]
	corners = corners[1:]

	for i := range size - 1 {
		pool := &edges
		if i == size-2 {
			pool = &corners
		}
		for adjacent := range graph[grid[0][i]] {
			if index := slices.Index(*pool, adjacent); index != -1 {
				*pool = slices.Delete(*pool, index, index+1)
				grid[0][i+1] = adjacent
				break
			}
		}
	}

	for j := range size - 1 {
		for i := range size {
			lastRow := j == size-2
			sideCol := i == 0 || i == size-1

			pool := &middle
			switch {
			case lastRow && sideCol:
				pool = &corners
			case lastRow || sideCol:
				pool = &edges
			}
			for adjacent := range graph[grid[j][i]] {
				if index := slices.Index(*pool, adjacent); index != -1 {
					*pool = slices.Delete(*pool, index, index+1)
					grid[j+1][i] = adjacent
					break
				}
			}
		}
	}

	if !part2 {
		return strconv.Itoa(grid[size/2][size/2]), nil
	}

	type pos struct {
		x int
		y int
	}

	pos1 := pos{}
	pos2 := pos{}
	pos3 := pos{}
	pos2026 := pos{}

	for j := range size {
		for i := range size {
			switch grid[j][i] {
			case 1:
				pos1 = pos{x: j, y: i}
			case 2:
				pos2 = pos{x: j, y: i}
			case 3:
				pos3 = pos{x: j, y: i}
			case 2026:
				pos2026 = pos{x: j, y: i}
			}
		}
	}

	rotations := []pos{
		{x: 1, y: 1},
		{x: -1, y: 1},
		{x: -1, y: -1},
		{x: 1, y: -1},
	}

	reflections := []pos{
		{x: 1, y: 1},
		{x: -1, y: -1},
	}

	apply := func(in pos, ops ...pos) pos {
		for _, op := range ops {
			in = pos{x: in.x * op.x, y: in.y * op.y}
		}
		return in
	}

	for _, reflection := range reflections {
		for _, rotation := range rotations {
			pos1R := apply(pos1, reflection, rotation)
			pos2R := apply(pos2, reflection, rotation)
			pos3R := apply(pos3, reflection, rotation)
			pos2026R := apply(pos2026, reflection, rotation)

			t := pos{x: 47 - pos1R.x, y: 30 - pos1R.y}

			pos2T := pos{x: pos2R.x + t.x, y: pos2R.y + t.y}
			pos3T := pos{x: pos3R.x + t.x, y: pos3R.y + t.y}
			pos2026T := pos{x: pos2026R.x + t.x, y: pos2026R.y + t.y}

			if pos2T.x == 29 && pos2T.y == 59 && pos3T.x == 56 && pos3T.y == 35 {
				return fmt.Sprintf("%d,%d", pos2026T.x, pos2026T.y), nil
			}
		}
	}

	return "", errors.New("Couldn't find transformation")
}
