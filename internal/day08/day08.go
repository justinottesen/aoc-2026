package day08

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
)

func Part1(input io.Reader) (string, error) {
	var seed string
	var start, length int

	n, err := fmt.Fscanf(input, "Seed: %s\nPassword start: %d\nPassword length: %d", &seed, &start, &length)
	if err != nil {
		return "", err
	} else if n != 3 {
		return "", errors.New("Unable to process input")
	}

	value := make([]byte, 0, start+length)
	value = append(value, seed...)
	for i := 1; len(value) < start+length; i++ {
		ext := bytes.Clone(value[i-1 : i+(i-1)])
		slices.Reverse(ext)
		value = append(value, ext...)
	}

	out := string(value[start-1 : start+length-1])

	return out, nil
}
