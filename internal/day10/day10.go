package day10

import (
	"bufio"
	"io"
	"strconv"
)

type point struct {
	r, c int
}

const inf = int(1e9)

var dirs = [4]point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

func parseMaps(input io.Reader) [][]string {
	var maps [][]string
	var cur []string

	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if len(cur) > 0 {
				maps = append(maps, cur)
				cur = nil
			}
			continue
		}
		cur = append(cur, line)
	}
	if len(cur) > 0 {
		maps = append(maps, cur)
	}
	return maps
}

func Part1(input io.Reader) (string, error) {

	maps := parseMaps(input)

	total := 1
	for _, m := range maps {
		var agents, goals []point
		for r := range m {
			for c := range m[r] {
				switch m[r][c] {
				case '@':
					agents = append(agents, point{r: r, c: c})
				case 'S':
					goals = append(goals, point{r: r, c: c})
				}
			}
		}

		n := len(agents)

		cost := make([][]int, n)
		for i := range cost {
			cost[i] = make([]int, n)
		}

		for j, g := range goals {
			dist := bfs(m, g)
			for i, a := range agents {
				if d := dist[a.r][a.c]; d >= 0 {
					cost[i][j] = d
				} else {
					cost[i][j] = inf
				}
			}
		}

		total *= hungarian(cost)
	}
	return strconv.Itoa(total), nil
}

func bfs(grid []string, src point) [][]int {
	dist := make([][]int, len(grid))
	for r := range dist {
		dist[r] = make([]int, len(grid[r]))
		for c := range dist[r] {
			dist[r][c] = -1
		}
	}
	dist[src.r][src.c] = 0
	queue := []point{src}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			nr, nc := p.r+d.r, p.c+d.c
			if nr < 0 || nr >= len(grid) || nc < 0 || nc >= len(grid[nr]) {
				continue
			}
			if grid[nr][nc] == '#' || dist[nr][nc] != -1 {
				continue
			}
			dist[nr][nc] = dist[p.r][p.c] + 1
			queue = append(queue, point{nr, nc})
		}
	}
	return dist
}

// hungarian returns the minimum cost of a perfect matching on an n x n
// cost matrix. O(n^3).
func hungarian(cost [][]int) int {
	n := len(cost)
	u := make([]int, n+1)
	v := make([]int, n+1)
	p := make([]int, n+1) // p[j] = row matched to column j (1-based, 0 = none)
	way := make([]int, n+1)
	for i := 1; i <= n; i++ {
		p[0] = i
		j0 := 0
		minv := make([]int, n+1)
		used := make([]bool, n+1)
		for j := range minv {
			minv[j] = int(^uint(0) >> 1)
		}
		for {
			used[j0] = true
			i0, delta, j1 := p[j0], int(^uint(0)>>1), 0
			for j := 1; j <= n; j++ {
				if used[j] {
					continue
				}
				cur := cost[i0-1][j-1] - u[i0] - v[j]
				if cur < minv[j] {
					minv[j] = cur
					way[j] = j0
				}
				if minv[j] < delta {
					delta = minv[j]
					j1 = j
				}
			}
			for j := 0; j <= n; j++ {
				if used[j] {
					u[p[j]] += delta
					v[j] -= delta
				} else {
					minv[j] -= delta
				}
			}
			j0 = j1
			if p[j0] == 0 {
				break
			}
		}
		for j0 != 0 {
			j1 := way[j0]
			p[j0] = p[j1]
			j0 = j1
		}
	}
	total := 0
	for j := 1; j <= n; j++ {
		total += cost[p[j]-1][j-1]
	}
	return total
}
