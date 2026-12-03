package aoc

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

type Solver func(io.Reader) (string, error)

func Fetch(day int) (string, error) {
	path := filepath.Join("internal", fmt.Sprintf("day%02d", day), "input_real.txt")

	if _, err := os.Stat(path); err == nil {
		return path, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	token := os.Getenv("AOC_SESSION")
	if token == "" {
		return "", fmt.Errorf("AOC_SESSION must be set to fetch puzzle input")
	}

	url := fmt.Sprintf("https://adventofcode.com/2026/day/%d/input", day)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.AddCookie(&http.Cookie{Name: "session", Value: token})
	req.Header.Set("User-Agent", "github.com/justinottesen/aoc-2026")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", fmt.Errorf("fetch day %d: %s: %s", day, resp.Status, body)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".input_real-*.tmp")
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()

	if _, err = io.Copy(tmp, resp.Body); err != nil {
		return "", err
	}

	if err = os.Rename(tmp.Name(), path); err != nil {
		return "", err
	}

	log.Println(path)
	return path, nil
}

func Run(input string, solver Solver) (string, error) {
	file, err := os.Open(input)
	if err != nil {
		return "", err
	}
	defer file.Close()

	solution, err := solver(file)
	if err != nil {
		return "", err
	}

	return solution, nil
}
