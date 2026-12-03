package day02

import (
	"bufio"
	"errors"
	"io"
	"strconv"
)

var sequence = []rune("roygbv")

func Part1(input io.Reader) (string, error) {

	index := 0

	reader := bufio.NewReader(input)
	for {
		r, _, err := reader.ReadRune()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return "", err
		}
		index++
		for sequence[index%len(sequence)] != r {
			index++
		}
	}

	return strconv.Itoa(index), nil
}
