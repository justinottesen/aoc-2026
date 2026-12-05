package day05

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

type Button struct {
	val string
	fn  func(int) (int, error)
}

func Part1(input io.Reader) (string, error) {
	return solution(input, math.MaxInt, 3)
}

func Part2(input io.Reader) (string, error) {
	return solution(input, 9999, math.MaxInt)
}

func solution(input io.Reader, max_val int, max_presses int) (string, error) {
	scanner := bufio.NewScanner(input)
	scanner.Split(bufio.ScanWords)

	buttons := []Button{}
	for scanner.Scan() {
		button := scanner.Text()
		switch {
		case strings.Contains(button, "*"):
			var value int
			n, err := fmt.Sscanf(button, "[*%d]", &value)
			if err != nil {
				return "", err
			}
			if n != 1 {
				return "", fmt.Errorf("failed to scan %s", button)
			}
			buttons = append(buttons, Button{val: button, fn: func(i int) (int, error) { return i * value, nil }})
		case strings.Contains(button, "/"):
			var value int
			n, err := fmt.Sscanf(button, "[/%d]", &value)
			if err != nil {
				return "", err
			}
			if n != 1 {
				return "", fmt.Errorf("failed to scan %s", button)
			}
			buttons = append(buttons, Button{val: button, fn: func(i int) (int, error) { return i / value, nil }})
		case strings.Contains(button, "->"):
			var before, after int
			n, err := fmt.Sscanf(button, "[%d->%d]", &before, &after)
			if err != nil {
				return "", err
			}
			if n != 2 {
				return "", fmt.Errorf("failed to scan %s", button)
			}
			buttons = append(buttons, Button{val: button, fn: func(i int) (int, error) {
				return strconv.Atoi(strings.ReplaceAll(strconv.Itoa(i), strconv.Itoa(before), strconv.Itoa(after)))
			}})
		case strings.Contains(button, "oct"):
			buttons = append(buttons, Button{val: button, fn: func(i int) (int, error) {
				return strconv.Atoi(strconv.FormatInt(int64(i), 8))
			}})
		case strings.Contains(button, "bksp"):
			buttons = append(buttons, Button{val: button, fn: func(i int) (int, error) { return i / 10, nil }})
		default:
			var value int
			n, err := fmt.Sscanf(button, "[%d]", &value)
			if err != nil {
				return "", err
			}
			if n != 1 {
				return "", fmt.Errorf("failed to scan %s", button)
			}
			buttons = append(buttons, Button{val: button, fn: func(i int) (int, error) { return i*10 + value, nil }})
		}
	}

	type state struct {
		value   int
		presses int
	}

	generated := map[int]int{0: 0}
	queue := []state{{value: 0, presses: 0}}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, button := range buttons {
			next, err := button.fn(curr.value)
			if err != nil {
				return "", err
			}
			if next > max_val {
				continue
			}
			if _, visited := generated[next]; visited {
				continue
			}
			if curr.presses < max_presses {
				generated[next] = curr.presses + 1
				queue = append(queue, state{value: next, presses: curr.presses + 1})
			}
		}
	}

	total := 0
	for k := range generated {
		total += k
	}

	return strconv.Itoa(total), nil
}
