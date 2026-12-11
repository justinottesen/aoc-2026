package day10

import (
	"fmt"
	"io"
	"sort"
	"strconv"
)

// chamber is one sealed region containing exactly one agent and one goal.
type chamber struct {
	n           int        // number of free cells
	next        [][4]int32 // next[cell][dir] = cell after the command (itself if blocked)
	pred        [][4][]int32
	start, goal int
}

func (ch *chamber) signature() string {
	return fmt.Sprint(ch.next, ch.start, ch.goal)
}

// splitChambers flood-fills the map into connected regions and checks that
// each region holding an agent or goal holds exactly one of each.
func splitChambers(grid []string) ([]*chamber, error) {
	id := make([][]int32, len(grid))
	for r := range id {
		id[r] = make([]int32, len(grid[r]))
		for c := range id[r] {
			id[r][c] = -1
		}
	}
	free := func(r, c int) bool {
		return r >= 0 && r < len(grid) && c >= 0 && c < len(grid[r]) && grid[r][c] != '#'
	}
	var out []*chamber
	for r0 := range grid {
		for c0 := 0; c0 < len(grid[r0]); c0++ {
			if !free(r0, c0) || id[r0][c0] != -1 {
				continue
			}
			cells := []point{{r0, c0}}
			id[r0][c0] = 0
			for i := 0; i < len(cells); i++ {
				p := cells[i]
				for _, d := range dirs {
					nr, nc := p.r+d.r, p.c+d.c
					if free(nr, nc) && id[nr][nc] == -1 {
						id[nr][nc] = int32(len(cells))
						cells = append(cells, point{nr, nc})
					}
				}
			}
			ch := &chamber{n: len(cells), start: -1, goal: -1}
			agents, goals := 0, 0
			ch.next = make([][4]int32, ch.n)
			ch.pred = make([][4][]int32, ch.n)
			for i, p := range cells {
				switch grid[p.r][p.c] {
				case '@':
					agents++
					ch.start = i
				case 'S':
					goals++
					ch.goal = i
				}
				for d, dd := range dirs {
					nr, nc := p.r+dd.r, p.c+dd.c
					if free(nr, nc) {
						ch.next[i][d] = id[nr][nc]
					} else {
						ch.next[i][d] = int32(i)
					}
				}
			}
			for i := range cells {
				for d := 0; d < 4; d++ {
					j := ch.next[i][d]
					ch.pred[j][d] = append(ch.pred[j][d], int32(i))
				}
			}
			if agents == 0 && goals == 0 {
				continue
			}
			if agents != 1 || goals != 1 {
				return nil, fmt.Errorf("region at row %d col %d has %d agents and %d goals; chambers are not separated one-to-one", r0+1, c0+1, agents, goals)
			}
			out = append(out, ch)
		}
	}
	return out, nil
}

// group is a set of chambers searched jointly, with mixed-radix state encoding.
type group struct {
	chs  []*chamber
	mult []uint64
	size uint64
}

func newGroup(chs []*chamber) *group {
	g := &group{chs: chs, mult: make([]uint64, len(chs)), size: 1}
	for i, ch := range chs {
		g.mult[i] = g.size
		g.size *= uint64(ch.n)
	}
	return g
}

func (g *group) encode(pos []int32) uint64 {
	var k uint64
	for i, p := range pos {
		k += uint64(p) * g.mult[i]
	}
	return k
}

func (g *group) decode(k uint64, pos []int32) {
	for i, ch := range g.chs {
		pos[i] = int32(k % uint64(ch.n))
		k /= uint64(ch.n)
	}
}

func (g *group) goalKey() uint64 {
	var k uint64
	for i, ch := range g.chs {
		k += uint64(ch.goal) * g.mult[i]
	}
	return k
}

func (g *group) startKey() uint64 {
	var k uint64
	for i, ch := range g.chs {
		k += uint64(ch.start) * g.mult[i]
	}
	return k
}

const unreached = 0xFFFF

// distToGoal runs a backward BFS from the all-on-goal state and returns, for
// every joint state of the group, the fewest commands needed to reach it.
func (g *group) distToGoal() []uint16 {
	dist := make([]uint16, g.size)
	for i := range dist {
		dist[i] = unreached
	}
	gk := g.goalKey()
	dist[gk] = 0
	queue := []uint64{gk}
	pos := make([]int32, len(g.chs))
	var rec func(i int, d int, key uint64, nd uint16)
	rec = func(i int, d int, key uint64, nd uint16) {
		if i == len(g.chs) {
			if dist[key] == unreached {
				dist[key] = nd
				queue = append(queue, key)
			}
			return
		}
		for _, p := range g.chs[i].pred[pos[i]][d] {
			rec(i+1, d, key+uint64(p)*g.mult[i], nd)
		}
	}
	for h := 0; h < len(queue); h++ {
		k := queue[h]
		g.decode(k, pos)
		nd := dist[k] + 1
		for d := range 4 {
			rec(0, d, 0, nd)
		}
	}
	return dist
}

// solve returns the fewest commands that put every agent on its goal at the
// same time, or -1 if impossible.
func solve(chs []*chamber, pdbLimit uint64) int {
	// Identical chambers behave identically, so keep one of each.
	seen := map[string]bool{}
	var uniq []*chamber
	for _, ch := range chs {
		s := ch.signature()
		if !seen[s] {
			seen[s] = true
			uniq = append(uniq, ch)
		}
	}
	sort.SliceStable(uniq, func(i, j int) bool { return uniq[i].n > uniq[j].n })

	// Greedily pack chambers into groups small enough to solve exactly.
	var groups []*group
	var cur []*chamber
	size := uint64(1)
	for _, ch := range uniq {
		if len(cur) > 0 && size*uint64(ch.n) > pdbLimit {
			groups = append(groups, newGroup(cur))
			cur, size = nil, 1
		}
		cur = append(cur, ch)
		size *= uint64(ch.n)
	}
	groups = append(groups, newGroup(cur))

	pdbs := make([][]uint16, len(groups))
	for i, g := range groups {
		pdbs[i] = g.distToGoal()
	}
	if len(groups) == 1 {
		d := pdbs[0][groups[0].startKey()]
		if d == unreached {
			return -1
		}
		return int(d)
	}

	// Several groups: A* over the full joint state. Each group's exact
	// distance is a lower bound for the whole, so their max is admissible
	// (and consistent, since one command changes each by at most 1).
	full := newGroup(uniq)
	offs := make([]int, len(groups))
	o := 0
	for i, g := range groups {
		offs[i] = o
		o += len(g.chs)
	}
	heur := func(pos []int32) int {
		h := 0
		for i, g := range groups {
			d := pdbs[i][g.encode(pos[offs[i]:offs[i]+len(g.chs)])]
			if d == unreached {
				return -1
			}
			if int(d) > h {
				h = int(d)
			}
		}
		return h
	}

	type node struct {
		key uint64
		g   int32
	}
	pos := make([]int32, len(uniq))
	npos := make([]int32, len(uniq))
	for i, ch := range uniq {
		pos[i] = int32(ch.start)
	}
	h0 := heur(pos)
	if h0 < 0 {
		return -1
	}
	best := map[uint64]int32{full.encode(pos): 0}
	buckets := make([][]node, h0+1)
	buckets[h0] = append(buckets[h0], node{full.encode(pos), 0})
	goal := full.goalKey()
	expanded := 0
	for f := h0; f < len(buckets); f++ {
		for len(buckets[f]) > 0 {
			b := buckets[f]
			nd := b[len(b)-1]
			buckets[f] = b[:len(b)-1]
			if best[nd.key] != nd.g {
				continue
			}
			if nd.key == goal {
				return int(nd.g)
			}
			expanded++
			full.decode(nd.key, pos)
			for d := 0; d < 4; d++ {
				for i, ch := range uniq {
					npos[i] = ch.next[pos[i]][d]
				}
				nk := full.encode(npos)
				if nk == nd.key {
					continue
				}
				ng := nd.g + 1
				if old, ok := best[nk]; ok && old <= ng {
					continue
				}
				h := heur(npos)
				if h < 0 {
					continue
				}
				best[nk] = ng
				nf := int(ng) + h
				for len(buckets) <= nf {
					buckets = append(buckets, nil)
				}
				buckets[nf] = append(buckets[nf], node{nk, ng})
			}
		}
	}
	return -1
}

func Part2(input io.Reader) (string, error) {
	maps := parseMaps(input)

	total := 1
	for _, m := range maps {
		chs, err := splitChambers(m)
		if err != nil {
			continue
		}
		turns := solve(chs, 200_000)
		if turns < 0 {
			continue
		}
		total *= turns
	}
	return strconv.Itoa(total), nil
}
