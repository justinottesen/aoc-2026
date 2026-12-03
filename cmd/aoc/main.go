package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/justinottesen/aoc-2026/internal/day01"
	"github.com/justinottesen/aoc-2026/internal/day02"
	"github.com/justinottesen/aoc-2026/internal/day03"
)

type args struct {
	day   int
	part  int
	input string
}

type Solver func(io.Reader) (string, error)

var days = map[int]map[int]Solver{
	1: {1: day01.Part1, 2: day01.Part2},
	2: {1: day02.Part1, 2: day02.Part2},
	3: {1: day03.Part1, 2: day03.Part2},
}

func main() {
	var args args
	flag.IntVar(&args.day, "day", -1, "day to run")
	flag.IntVar(&args.part, "part", -1, "part to run")
	flag.StringVar(&args.input, "input", "", "input file")

	flag.Parse()

	parts, ok := days[args.day]
	if !ok {
		log.Fatalf("Day %d unspecified, invalid, or not implemented", args.day)
	}

	solver, ok := parts[args.part]
	if !ok {
		log.Fatalf("Part %d unspecified, invalid, or not implemented", args.part)
	}

	if args.input == "" {
		log.Fatalf("Input file is required")
	}
	file, err := os.Open(args.input)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	solution, err := solver(file)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Solution: ", solution)
}
