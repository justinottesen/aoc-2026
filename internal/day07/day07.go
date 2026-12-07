package day07

import (
	"bufio"
	"fmt"
	"io"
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
	scanner := bufio.NewScanner(input)

	relations := make(Relations)

	for scanner.Scan() {
		line := scanner.Text()
		var relation Relation
		switch {
		case strings.Contains(line, "at"):
			relation.kind = At
			if n, err := fmt.Sscanf(line, "%s is at %d,%d", &relation.result, &relation.point.x, &relation.point.y); err != nil {
				return "", err
			} else if n != 3 {
				return "", fmt.Errorf("invalid line %s", line)
			}
		case strings.Contains(line, "from"):
			relation.kind = From
			if n, err := fmt.Sscanf(line, "%s is %d,%d from %s", &relation.result, &relation.point.x, &relation.point.y, &relation.dep1); err != nil {
				return "", err
			} else if n != 4 {
				return "", fmt.Errorf("invalid line %s", line)
			}
		case strings.Contains(line, "between"):
			relation.kind = Between
			if n, err := fmt.Sscanf(line, "%s is between %s and %s", &relation.result, &relation.dep1, &relation.dep2); err != nil {
				return "", err
			} else if n != 3 {
				return "", fmt.Errorf("invalid line %s", line)
			}
		}

		relations[relation.result] = relation
	}

	var find func(string) Point
	find = func(name string) Point {
		switch relation := relations[name]; relation.kind {
		case At:
			return relation.point
		case From:
			dep := find(relation.dep1)
			return Point{x: dep.x + relation.point.x, y: dep.y + relation.point.y}
		case Between:
			dep1 := find(relation.dep1)
			dep2 := find(relation.dep2)
			return Point{x: (dep1.x + dep2.x) / 2, y: (dep1.y + dep2.y) / 2}
		}
		panic("missing point")
	}

	shovel := find("SHOVEL")

	return fmt.Sprintf("%d,%d", shovel.x, shovel.y), nil
}
