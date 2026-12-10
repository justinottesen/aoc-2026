package day09

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Direction bits.
const (
	up = 1 << iota
	right
	down
	left
)

// dirs is indexed by direction: 0 up, 1 right, 2 down, 3 left.
var dirs = [4]struct{ bit, opp int }{
	{up, 2},
	{right, 3},
	{down, 0},
	{left, 1},
}

// The six trace shapes: which directions each connects, and its base print time.
// They are exactly the six ways to pick two of the four directions.
var shapes = [6]struct {
	ch   byte
	conn int
	cost int
}{
	{'|', up | down, 2},
	{'-', left | right, 3},
	{'F', down | right, 5},
	{'7', down | left, 7},
	{'L', up | right, 11},
	{'J', up | left, 13},
}

func Part1(input io.Reader) (string, error) {
	return solution(input, false)
}

func Part2(input io.Reader) (string, error) {
	return solution(input, true)
}

// The board is modelled by the links between neighbouring cells rather than by
// the cells themselves. Each link is unknown, on (a trace runs across it) or
// off. A cell's shape is just which two of its links are on.
//
// Part 1 only uses the rule that every trace cell has exactly two links on.
// Because every pair of directions is a shape, that rule deduces exactly the
// shapes the puzzle's local reasoning does. Part 2 adds the rule that the traces
// form one loop, and guesses (with backtracking) if the rules ever get stuck.
func solution(input io.Reader, fullLoop bool) (string, error) {
	grid, err := readGrid(input)
	if err != nil {
		return "", err
	}
	w := len(grid[0])
	s := newSolver(grid, fullLoop)

	// Tiles that are already drawn fix all four of their links.
	for r, line := range grid {
		for c := range w {
			i := strings.IndexByte("|-F7LJ", line[c])
			if i < 0 {
				if line[c] != '.' && line[c] != '#' {
					return "", fmt.Errorf("unexpected tile %q at row %d, col %d", line[c], r, c)
				}
				continue
			}
			v := r*w + c
			for d, dir := range dirs {
				want := shapes[i].conn&dir.bit != 0
				l := s.cellOf[v][d]
				switch {
				case l < 0 && want:
					return "", fmt.Errorf("tile at row %d, col %d points at a wall", r, c)
				case l < 0:
				case want && !s.set(l, linkOn), !want && !s.set(l, linkOff):
					return "", fmt.Errorf("tile at row %d, col %d conflicts with its neighbours", r, c)
				}
			}
		}
	}

	for v, open := range s.open {
		if open {
			s.queue = append(s.queue, v)
		}
	}
	if !s.propagate() {
		return "", errors.New("the board contradicts itself")
	}
	if fullLoop && !s.search() {
		return "", errors.New("no single closed loop fits this board")
	}

	// Count every cell whose shape is known, i.e. has two links on. After
	// Part 2's search that is every trace cell.
	total := 0
	for v, open := range s.open {
		if !open {
			continue
		}
		conn := 0
		for d, l := range s.cellOf[v] {
			if l >= 0 && s.state[l] == linkOn {
				conn |= dirs[d].bit
			}
		}
		for _, sh := range shapes {
			if sh.conn == conn {
				total += sh.cost * (1 + v/w + 1000*(v%w))
			}
		}
	}
	return strconv.Itoa(total), nil
}

// readGrid reads the board as one string per row, checking it is rectangular.
func readGrid(input io.Reader) ([]string, error) {
	var grid []string
	sc := bufio.NewScanner(input)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		if line := strings.TrimRight(sc.Text(), "\r \t"); line != "" {
			grid = append(grid, line)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(grid) == 0 {
		return nil, errors.New("empty input")
	}
	for r, line := range grid {
		if len(line) != len(grid[0]) {
			return nil, errors.New("ragged grid at line " + strconv.Itoa(r+1))
		}
	}
	return grid, nil
}

const (
	linkUnknown int8 = iota
	linkOn
	linkOff
)

type solver struct {
	fullLoop bool     // enforce the single-loop rule (Part 2)
	links    [][2]int // link -> the two cells it joins
	cellOf   [][4]int // cell -> link in each direction (index into dirs), -1 if none
	open     []bool   // cell is a trace, not an obstruction
	state    []int8   // link -> linkUnknown/linkOn/linkOff
	partner  []int    // for a cell with 0 or 1 on-links: the cell at the other end of its path
	cells    int      // number of trace cells, which is also the loop length
	onCount  int      // number of links currently on
	trail    []change // every mutation, so a failed guess can be rolled back
	queue    []int    // cells to re-examine
}

// change records one mutation so it can be undone.
type change struct {
	link    bool // true: state[idx] was set; false: partner[idx] was overwritten
	idx     int
	oldPart int
}

// newSolver creates a link between every pair of horizontally or vertically
// adjacent trace cells, all of them unknown.
func newSolver(grid []string, fullLoop bool) *solver {
	h, w := len(grid), len(grid[0])
	s := &solver{
		fullLoop: fullLoop,
		cellOf:   make([][4]int, h*w),
		open:     make([]bool, h*w),
		partner:  make([]int, h*w),
	}
	for v := range s.cellOf {
		s.cellOf[v] = [4]int{-1, -1, -1, -1}
		s.partner[v] = v // a lone cell is a path of length 0: both ends are itself
		if s.open[v] = grid[v/w][v%w] != '#'; s.open[v] {
			s.cells++
		}
	}
	for v, open := range s.open {
		if !open {
			continue
		}
		if c := v % w; c+1 < w && s.open[v+1] {
			s.addLink(v, v+1, 1) // right
		}
		if r := v / w; r+1 < h && s.open[v+w] {
			s.addLink(v, v+w, 2) // down
		}
	}
	return s
}

// addLink joins a to b, where b lies in direction d from a.
func (s *solver) addLink(a, b, d int) {
	l := len(s.links)
	s.links = append(s.links, [2]int{a, b})
	s.state = append(s.state, linkUnknown)
	s.cellOf[a][d] = l
	s.cellOf[b][dirs[d].opp] = l
}

// set decides link l, returning false if that is immediately impossible.
func (s *solver) set(l int, val int8) bool {
	if s.state[l] == val {
		return true
	}
	if s.state[l] != linkUnknown {
		return false
	}
	a, b := s.links[l][0], s.links[l][1]
	if val == linkOn {
		if s.fullLoop {
			// Joining a and b merges the path ending at a with the path ending
			// at b. If they are the two ends of the same path, this closes a
			// loop, which is only allowed if that loop uses every cell.
			ea, eb := s.partner[a], s.partner[b]
			if ea == b {
				if s.onCount+1 != s.cells {
					return false
				}
			} else {
				s.setPartner(ea, eb)
				s.setPartner(eb, ea)
				s.queue = append(s.queue, ea, eb) // their loop-closing options changed
			}
		}
		s.onCount++
	}
	s.state[l] = val
	s.trail = append(s.trail, change{link: true, idx: l})
	s.queue = append(s.queue, a, b)
	return true
}

func (s *solver) setPartner(v, p int) {
	s.trail = append(s.trail, change{idx: v, oldPart: s.partner[v]})
	s.partner[v] = p
}

// undo rolls the trail back to length mark.
func (s *solver) undo(mark int) {
	for len(s.trail) > mark {
		ch := s.trail[len(s.trail)-1]
		s.trail = s.trail[:len(s.trail)-1]
		if !ch.link {
			s.partner[ch.idx] = ch.oldPart
			continue
		}
		if s.state[ch.idx] == linkOn {
			s.onCount--
		}
		s.state[ch.idx] = linkUnknown
	}
	s.queue = s.queue[:0]
}

// propagate applies the forcing rules to queued cells until none apply.
// It returns false on a contradiction.
func (s *solver) propagate() bool {
	for len(s.queue) > 0 {
		v := s.queue[len(s.queue)-1]
		s.queue = s.queue[:len(s.queue)-1]

		on, unknown := s.count(v)
		if on > 2 || on+unknown < 2 {
			return false // too many links, or not enough left to reach two
		}
		if unknown == 0 {
			continue
		}
		var force int8
		switch {
		case on == 2:
			force = linkOff // already full: everything else is off
		case on+unknown == 2:
			force = linkOn // exactly enough left: all of them are on
		}
		for _, l := range s.cellOf[v] {
			if l < 0 || s.state[l] != linkUnknown {
				continue
			}
			if force != linkUnknown {
				if !s.set(l, force) {
					return false
				}
				continue
			}
			// v is the end of a path. A link straight to the path's other end
			// would close a loop early, so it must be off.
			if s.fullLoop && on == 1 && s.other(l, v) == s.partner[v] && s.onCount+1 != s.cells {
				if !s.set(l, linkOff) {
					return false
				}
			}
		}
	}
	return true
}

// count returns how many of v's links are on and how many are still unknown.
func (s *solver) count(v int) (on, unknown int) {
	for _, l := range s.cellOf[v] {
		if l < 0 {
			continue
		}
		switch s.state[l] {
		case linkOn:
			on++
		case linkUnknown:
			unknown++
		}
	}
	return on, unknown
}

func (s *solver) other(l, v int) int {
	if s.links[l][0] == v {
		return s.links[l][1]
	}
	return s.links[l][0]
}

// search guesses a link when propagation is stuck, backtracking on failure.
func (s *solver) search() bool {
	l := s.pickLink()
	if l < 0 {
		return true // everything decided without contradiction: one full loop
	}
	mark := len(s.trail)
	for _, val := range [2]int8{linkOn, linkOff} {
		if s.set(l, val) && s.propagate() && s.search() {
			return true
		}
		s.undo(mark)
	}
	return false
}

// pickLink chooses an undecided link to guess, preferring the end of an
// existing path, where a wrong guess tends to fail fastest. -1 means none left.
func (s *solver) pickLink() int {
	fallback := -1
	for v, open := range s.open {
		if !open {
			continue
		}
		on, unknown := s.count(v)
		if unknown == 0 {
			continue
		}
		for _, l := range s.cellOf[v] {
			if l < 0 || s.state[l] != linkUnknown {
				continue
			}
			if on == 1 {
				return l
			}
			if fallback < 0 {
				fallback = l
			}
		}
	}
	return fallback
}
