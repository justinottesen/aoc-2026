package day11

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	Acc   = "acc"
	Plus  = "+"
	Minus = "-"
	Gt    = ">"
	Lt    = "<"
)

func checkCondition(acc, val int, op string) bool {
	switch op {
	case Gt:
		return acc > val
	case Lt:
		return acc < val
	default:
		panic("Invalid condition")
	}
}

func applyOp(acc, val int, op string) int {
	switch op {
	case Plus:
		return acc + val
	case Minus:
		return acc - val
	default:
		panic("Invalid condition")
	}
}

func Part1(input io.Reader) (string, error) {
	acc := 2026
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		line := scanner.Text()
		operation, condition, hasCondition := strings.Cut(line, " if ")
		var var1, var2, op string
		if hasCondition {
			_, err := fmt.Sscanf(condition, "%s %s %s", &var1, &op, &var2)
			if err != nil {
				return "", err
			}
			swap := false
			if var1 != Acc {
				swap = true
				var2 = var1
			}
			condVal, err := strconv.Atoi(var2)
			if err != nil {
				return "", err
			}
			if swap {
				acc, condVal = condVal, acc
			}
			if !checkCondition(acc, condVal, op) {
				continue
			}
		}
		_, err := fmt.Sscanf(operation, "acc = %s %s %s", &var1, &op, &var2)
		if err != nil {
			return "", err
		}
		swap := false
		if var1 != Acc {
			swap = true
			var2 = var1
		}
		opVal, err := strconv.Atoi(var2)
		if err != nil {
			return "", err
		}
		if swap {
			acc, opVal = opVal, acc
		}
		acc = applyOp(acc, opVal, op)
	}

	return strconv.Itoa(acc), nil
}
