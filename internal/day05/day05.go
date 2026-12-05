package day05

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Button struct {
	val string
	fn  func(int) (int, error)
}

var identity Button = Button{
	val: "_",
	fn:  func(i int) (int, error) { return i, nil },
}

func Part1(input io.Reader) (string, error) {
	scanner := bufio.NewScanner(input)
	scanner.Split(bufio.ScanWords)

	buttons := []Button{
		identity,
	}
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

	generated := make(map[int]struct{})

	k := 3

	current := []*Button{
		&buttons[0], &buttons[0], &buttons[0],
	}
	var generate func(int) error
	generate = func(index int) error {
		if index == k {
			value := 0
			for i := range k {
				if next, err := current[i].fn(value); err != nil {
					return err
				} else {
					value = next
				}
			}
			generated[value] = struct{}{}
			return nil
		}

		for _, button := range buttons {
			current[index] = &button
			if err := generate(index + 1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := generate(0); err != nil {
		return "", err
	}

	total := 0
	for k := range generated {
		total += k
	}

	return strconv.Itoa(total), nil
}
