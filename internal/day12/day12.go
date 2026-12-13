package day12

import (
	"bufio"
	"container/heap"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	startRoom  = 'T'
	expansions = 8
)

// Sides are numbered N=0, E=1, S=2, W=3.
var (
	opposite = [4]int{2, 3, 0, 1}
	sideDR   = [4]int{-1, 0, 1, 0}
	sideDC   = [4]int{0, 1, 0, -1}
)

type room struct {
	pattern []string // recursive mode: grid of room names
	shape   []string // mundane mode: grid of '#' and '.'
}

// door is a doorway on the boundary of a block: which side, and how many
// mundane rooms along that side.
type door struct{ side, pos int }

// block summarises one room type deployed at one depth. Only "live" doors are
// kept: those from which some other boundary door of the block can be reached.
// Every other door is a dead end that no shortest path can pass through.
type block struct {
	doors []door
	index map[door]int
	dist  [][]int // steps between live doors, -1 if not connected
}

func Part1(input io.Reader) (string, error) {
	return solve(input, expansions)
}

func solve(input io.Reader, expansions int) (string, error) {
	rooms, order, err := parse(input)
	if err != nil {
		return "", err
	}
	id := map[rune]int{}
	for i, name := range order {
		id[name] = i
	}
	start, ok := id[startRoom]
	if !ok {
		return "", fmt.Errorf("no room %q in input", startRoom)
	}
	g := len(rooms[start].pattern) // rooms per side of a recursive pattern

	patterns := make([][]int, len(rooms))
	for x, r := range rooms {
		patterns[x] = make([]int, 0, g*g)
		for _, row := range r.pattern {
			for _, ch := range row {
				t, ok := id[ch]
				if !ok {
					return "", fmt.Errorf("room %q refers to unknown room %q", order[x], ch)
				}
				patterns[x] = append(patterns[x], t)
			}
		}
	}

	// Depth 0: mundane rooms, four candidate doors each.
	blocks := make([]block, len(rooms))
	for x, r := range rooms {
		d := doorDistances(r.shape)
		cand := []door{{0, 0}, {1, 0}, {2, 0}, {3, 0}}
		full := make([][]int, 4)
		for a := range full {
			full[a] = d[a][:]
		}
		blocks[x] = newBlock(cand, full)
	}

	// Build each depth from the one below. The starting pattern with zero
	// expansions is depth 1, so the final map is depth expansions+1.
	m := 1 // mundane rooms per side of a child block
	for depth := 1; depth <= expansions+1; depth++ {
		next := make([]block, len(rooms))
		for x := range rooms {
			if depth == expansions+1 && x != start {
				continue
			}
			next[x] = compose(patterns[x], blocks, g, m)
		}
		blocks = next
		m *= g
	}

	top := blocks[start]
	best := -1
	for a, da := range top.doors {
		if da.side != 3 {
			continue
		}
		for b, db := range top.doors {
			if db.side == 1 && top.dist[a][b] >= 0 && (best < 0 || top.dist[a][b] < best) {
				best = top.dist[a][b]
			}
		}
	}
	if best < 0 {
		return "", errors.New("no path from the left side to the right side")
	}
	return strconv.Itoa(best), nil
}

// newBlock keeps only the candidate doors that reach some other candidate.
func newBlock(cand []door, full [][]int) block {
	var keep []int
	for a := range cand {
		for b := range cand {
			if a != b && full[a][b] >= 0 {
				keep = append(keep, a)
				break
			}
		}
	}
	b := block{index: map[door]int{}, dist: make([][]int, len(keep))}
	for i, a := range keep {
		b.doors = append(b.doors, cand[a])
		b.index[cand[a]] = i
		b.dist[i] = make([]int, len(keep))
		for j, c := range keep {
			b.dist[i][j] = full[a][c]
		}
	}
	return b
}

// compose builds the summary of a block whose g*g children (types given by
// pattern, each m mundane rooms wide) are summarised by blocks. It searches a
// small graph whose nodes are the live doors of each child.
func compose(pattern []int, blocks []block, g, m int) block {
	base := make([]int, g*g+1)
	for c, t := range pattern {
		base[c+1] = base[c] + len(blocks[t].doors)
	}
	total := base[g*g]
	child := make([]int, total)

	// across[v] is the node on the other side of v's doorway, -1 if that
	// neighbour has no live door there, or -2 if v is on this block's boundary.
	across := make([]int, total)
	var cand []door
	var candNode []int
	for c, t := range pattern {
		i, j := c/g, c%g
		for k, d := range blocks[t].doors {
			v := base[c] + k
			child[v] = c
			ni, nj := i+sideDR[d.side], j+sideDC[d.side]
			if ni < 0 || ni >= g || nj < 0 || nj >= g {
				along := j
				if d.side%2 == 1 {
					along = i
				}
				across[v] = -2
				cand = append(cand, door{d.side, along*m + d.pos})
				candNode = append(candNode, v)
				continue
			}
			nc := ni*g + nj
			across[v] = -1
			if k2, ok := blocks[pattern[nc]].index[door{opposite[d.side], d.pos}]; ok {
				across[v] = base[nc] + k2
			}
		}
	}

	const inf = int(^uint(0) >> 1)
	full := make([][]int, len(cand))
	dist := make([]int, total)
	for a, src := range candNode {
		for v := range dist {
			dist[v] = inf
		}
		dist[src] = 0
		pq := &minHeap{{0, src}}
		relax := func(v, d int) {
			if d < dist[v] {
				dist[v] = d
				heap.Push(pq, item{d, v})
			}
		}
		for pq.Len() > 0 {
			cur := heap.Pop(pq).(item)
			if cur.dist > dist[cur.node] {
				continue
			}
			c := child[cur.node]
			inner := blocks[pattern[c]].dist[cur.node-base[c]]
			for k, w := range inner {
				if w > 0 {
					relax(base[c]+k, cur.dist+w)
				}
			}
			if o := across[cur.node]; o >= 0 {
				relax(o, cur.dist+1) // step through the doorway
			}
		}
		full[a] = make([]int, len(cand))
		for b, dst := range candNode {
			full[a][b] = -1
			if b != a && dist[dst] < inf {
				full[a][b] = dist[dst]
			}
		}
	}
	return newBlock(cand, full)
}

// doorDistances returns the step count between each pair of doors of a
// mundane room, or -1 where they are not connected (and on the diagonal).
func doorDistances(shape []string) [4][4]int {
	s := len(shape)
	mid := s / 2
	doors := [4][2]int{{0, mid}, {mid, s - 1}, {s - 1, mid}, {mid, 0}}
	var out [4][4]int
	for a := range doors {
		dist := make([]int, s*s)
		for i := range dist {
			dist[i] = -1
		}
		dist[doors[a][0]*s+doors[a][1]] = 0
		queue := [][2]int{doors[a]}
		for len(queue) > 0 {
			r, c := queue[0][0], queue[0][1]
			queue = queue[1:]
			for d := 0; d < 4; d++ {
				rr, cc := r+sideDR[d], c+sideDC[d]
				if rr < 0 || rr >= s || cc < 0 || cc >= s || shape[rr][cc] != '.' || dist[rr*s+cc] >= 0 {
					continue
				}
				dist[rr*s+cc] = dist[r*s+c] + 1
				queue = append(queue, [2]int{rr, cc})
			}
		}
		for b := range doors {
			out[a][b] = -1
			if b != a {
				out[a][b] = dist[doors[b][0]*s+doors[b][1]]
			}
		}
	}
	return out
}

func parse(input io.Reader) ([]room, []rune, error) {
	var rooms []room
	var order []rune
	var cur *room
	flush := func() error {
		if cur == nil {
			return nil
		}
		if len(cur.pattern) == 0 || len(cur.pattern) != len(cur.pattern[0]) ||
			len(cur.shape) == 0 || len(cur.shape) != len(cur.shape[0]) {
			return fmt.Errorf("room %q: incomplete diagrams", order[len(order)-1])
		}
		rooms = append(rooms, *cur)
		return nil
	}
	sc := bufio.NewScanner(input)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, `Room "`) {
			if err := flush(); err != nil {
				return nil, nil, err
			}
			name := []rune(strings.TrimPrefix(line, `Room "`))
			if len(name) == 0 {
				return nil, nil, errors.New("room with no name")
			}
			order = append(order, name[0])
			cur = &room{}
			continue
		}
		if cur == nil || line == "" {
			continue
		}
		switch {
		case len(cur.pattern) == 0 || len(cur.pattern) < len(cur.pattern[0]):
			cur.pattern = append(cur.pattern, line)
		case (len(cur.shape) == 0 || len(cur.shape) < len(cur.shape[0])) && strings.Trim(line, "#.") == "":
			cur.shape = append(cur.shape, line)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, nil, err
	}
	if err := flush(); err != nil {
		return nil, nil, err
	}
	if len(rooms) == 0 {
		return nil, nil, errors.New("no rooms found in input")
	}
	return rooms, order, nil
}

type item struct{ dist, node int }
type minHeap []item

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].dist < h[j].dist }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(item)) }
func (h *minHeap) Pop() any {
	old := *h
	it := old[len(old)-1]
	*h = old[:len(old)-1]
	return it
}
