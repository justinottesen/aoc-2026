package day06

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

type Graph map[int]map[int]struct{}

func Part1(input io.Reader) (string, error) {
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

	for j := range size/2 + 1 {
		for i := range size {
			pool := &middle
			if i == 0 || i == size-1 {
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

	return strconv.Itoa(grid[size/2][size/2]), nil
}
