package day09

import (
	"bufio"
	"errors"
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

var dirs = [4]struct{ bit, opp, dr, dc int }{
	{up, down, -1, 0},
	{right, left, 0, 1},
	{down, up, 1, 0},
	{left, right, 0, -1},
}

// The six trace shapes: which directions each connects, and its base print time.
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

const allShapes = 1<<6 - 1

func Part1(input io.Reader) (string, error) {
	var grid []string
	sc := bufio.NewScanner(input)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		if line := strings.TrimRight(sc.Text(), "\r \t"); line != "" {
			grid = append(grid, line)
		}
	}
	if err := sc.Err(); err != nil {
		return "", err
	}
	if len(grid) == 0 {
		return "", errors.New("empty input")
	}
	h, w := len(grid), len(grid[0])

	// cand[r][c] is a bitmask of shapes still possible; 0 means obstruction.
	cand := make([][]int, h)
	for r, line := range grid {
		if len(line) != w {
			return "", errors.New("ragged grid at line " + strconv.Itoa(r+1))
		}
		cand[r] = make([]int, w)
		for c := range w {
			switch ch := line[c]; ch {
			case '#':
			case '.':
				cand[r][c] = allShapes
			default:
				i := strings.IndexByte("|-F7LJ", ch)
				if i < 0 {
					return "", errors.New("unexpected tile " + strconv.Quote(string(ch)))
				}
				cand[r][c] = 1 << i
			}
		}
	}

	// must/can: the directions a cell certainly connects in / could connect in.
	// Only a tile whose shape is known tells its neighbours anything, which is
	// how the puzzle's worked examples behave.
	info := func(r, c int) (must, can int) {
		if r < 0 || r >= h || c < 0 || c >= w {
			return 0, 0 // off the board: never connects
		}
		m := cand[r][c]
		if m == 0 {
			return 0, 0 // obstruction: never connects
		}
		if m&(m-1) != 0 {
			return 0, up | right | down | left // undetermined: says nothing
		}
		for _, s := range shapes {
			if m&1 == 1 {
				return s.conn, s.conn
			}
			m >>= 1
		}
		return
	}

	for changed := true; changed; {
		changed = false
		for r := range h {
			for c := range w {
				m := cand[r][c]
				if m == 0 || m&(m-1) == 0 {
					continue // obstruction or already known
				}
				required, forbidden := 0, 0
				for _, d := range dirs {
					must, can := info(r+d.dr, c+d.dc)
					if must&d.opp != 0 {
						required |= d.bit
					}
					if can&d.opp == 0 {
						forbidden |= d.bit
					}
				}
				for i, s := range shapes {
					if s.conn&required != required || s.conn&forbidden != 0 {
						m &^= 1 << i
					}
				}
				if m == 0 {
					return "", errors.New("contradiction at row " + strconv.Itoa(r) + ", col " + strconv.Itoa(c))
				}
				if m != cand[r][c] {
					cand[r][c] = m
					changed = true
				}
			}
		}
	}

	total := 0
	for r := range h {
		for c := range w {
			for i, s := range shapes {
				if cand[r][c] == 1<<i {
					total += s.cost * (1 + r + 1000*c)
				}
			}
		}
	}
	return strconv.Itoa(total), nil
}
