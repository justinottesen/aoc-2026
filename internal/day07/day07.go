package day07

import (
	"bufio"
	"fmt"
	"io"
	"math/big"
	"strings"
)

type Point struct {
	x, y int
}

type RelationKind int

const (
	At RelationKind = iota
	From
	Between
)

type Relation struct {
	result string
	kind   RelationKind
	// Only relevant fields are set
	point      Point
	dep1, dep2 string
}

type Relations map[string]Relation

func Part1(input io.Reader) (string, error) {
	return solution(input, "SHOVEL")
}

func Part2(input io.Reader) (string, error) {
	return solution(input, "X")
}
func solution(input io.Reader, x string) (string, error) {
	scanner := bufio.NewScanner(input)

	// Every line becomes one linear equation over the points:
	//   sum(coef[i] * P[i]) = (rx, ry)
	type equation struct {
		coef   map[int]int64
		rx, ry int64
	}
	var equations []equation

	ids := make(map[string]int)
	id := func(name string) int {
		if i, ok := ids[name]; ok {
			return i
		}
		ids[name] = len(ids)
		return ids[name]
	}

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		eq := equation{coef: make(map[int]int64)}
		var a, b, c string
		switch {
		case strings.Contains(line, " is at "):
			// A = (x, y)
			if _, err := fmt.Sscanf(line, "%s is at %d,%d", &a, &eq.rx, &eq.ry); err != nil {
				return "", fmt.Errorf("invalid line %q: %w", line, err)
			}
			eq.coef[id(a)] += 1
		case strings.Contains(line, " from "):
			// A - B = (dx, dy)
			if _, err := fmt.Sscanf(line, "%s is %d,%d from %s", &a, &eq.rx, &eq.ry, &b); err != nil {
				return "", fmt.Errorf("invalid line %q: %w", line, err)
			}
			eq.coef[id(a)] += 1
			eq.coef[id(b)] -= 1
		case strings.Contains(line, " is between "):
			// 2A - B - C = (0, 0)
			if _, err := fmt.Sscanf(line, "%s is between %s and %s", &a, &b, &c); err != nil {
				return "", fmt.Errorf("invalid line %q: %w", line, err)
			}
			eq.coef[id(a)] += 2
			eq.coef[id(b)] -= 1
			eq.coef[id(c)] -= 1
		default:
			return "", fmt.Errorf("invalid line %q", line)
		}
		equations = append(equations, eq)
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}

	target, ok := ids[x]
	if !ok {
		return "", fmt.Errorf("Point %s not found", x)
	}

	// Build the augmented matrix: n coefficient columns, then the x and y right-hand sides.
	n := len(ids)
	m := make([][]*big.Rat, len(equations))
	for r, eq := range equations {
		m[r] = make([]*big.Rat, n+2)
		for c := range m[r] {
			m[r][c] = new(big.Rat)
		}
		for c, v := range eq.coef {
			m[r][c].SetInt64(v)
		}
		m[r][n].SetInt64(eq.rx)
		m[r][n+1].SetInt64(eq.ry)
	}

	// Gauss-Jordan elimination to reduced row echelon form.
	pivotRow := make(map[int]int) // column -> row holding its pivot
	row := 0
	for col := 0; col < n && row < len(m); col++ {
		p := -1
		for r := row; r < len(m); r++ {
			if m[r][col].Sign() != 0 {
				p = r
				break
			}
		}
		if p < 0 {
			continue
		}
		m[row], m[p] = m[p], m[row]
		inv := new(big.Rat).Inv(m[row][col])
		for c := col; c < n+2; c++ {
			m[row][c].Mul(m[row][c], inv)
		}
		for r := range m {
			if r == row || m[r][col].Sign() == 0 {
				continue
			}
			f := new(big.Rat).Set(m[r][col])
			for c := col; c < n+2; c++ {
				m[r][c].Sub(m[r][c], new(big.Rat).Mul(f, m[row][c]))
			}
		}
		pivotRow[col] = row
		row++
	}

	// Rows below the last pivot are all-zero on the left; a non-zero right-hand side is a contradiction.
	for r := row; r < len(m); r++ {
		if m[r][n].Sign() != 0 || m[r][n+1].Sign() != 0 {
			return "", fmt.Errorf("the relations contradict each other")
		}
	}

	// The target is determined only if its row depends on no free (non-pivot) point.
	r, ok := pivotRow[target]
	if !ok {
		return "", fmt.Errorf("Point %s could not be determined", x)
	}
	for c := 0; c < n; c++ {
		if c != target && m[r][c].Sign() != 0 {
			return "", fmt.Errorf("Point %s could not be determined", x)
		}
	}

	return fmt.Sprintf("%s,%s", m[r][n].RatString(), m[r][n+1].RatString()), nil
}
