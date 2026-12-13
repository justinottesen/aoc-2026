package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/justinottesen/aoc-2026/internal/aoc"
	"github.com/justinottesen/aoc-2026/internal/day01"
	"github.com/justinottesen/aoc-2026/internal/day02"
	"github.com/justinottesen/aoc-2026/internal/day03"
	"github.com/justinottesen/aoc-2026/internal/day04"
	"github.com/justinottesen/aoc-2026/internal/day05"
	"github.com/justinottesen/aoc-2026/internal/day06"
	"github.com/justinottesen/aoc-2026/internal/day07"
	"github.com/justinottesen/aoc-2026/internal/day08"
	"github.com/justinottesen/aoc-2026/internal/day09"
	"github.com/justinottesen/aoc-2026/internal/day10"
	"github.com/justinottesen/aoc-2026/internal/day11"
	"github.com/justinottesen/aoc-2026/internal/day12"
)

type args struct {
	day   int
	part  int
	input string
	fetch bool
}

var days = map[int]map[int]aoc.Solver{
	1:  {1: day01.Part1, 2: day01.Part2},
	2:  {1: day02.Part1, 2: day02.Part2},
	3:  {1: day03.Part1, 2: day03.Part2},
	4:  {1: day04.Part1, 2: day04.Part2},
	5:  {1: day05.Part1, 2: day05.Part2},
	6:  {1: day06.Part1, 2: day06.Part2},
	7:  {1: day07.Part1, 2: day07.Part2},
	8:  {1: day08.Part1, 2: day08.Part2},
	9:  {1: day09.Part1, 2: day09.Part2},
	10: {1: day10.Part1, 2: day10.Part2},
	11: {1: day11.Part1, 2: day11.Part2},
	12: {1: day12.Part1},
}

func main() {
	var args args
	flag.IntVar(&args.day, "day", -1, "day to run")
	flag.IntVar(&args.part, "part", -1, "part to run")
	flag.StringVar(&args.input, "input", "", "input file")
	flag.BoolVar(&args.fetch, "fetch", false, "whether to fetch the real input")

	flag.Parse()

	parts, ok := days[args.day]
	if !ok {
		log.Fatalf("Day %d unspecified, invalid, or not implemented", args.day)
	}

	solver, ok := parts[args.part]
	if !ok {
		log.Fatalf("Part %d unspecified, invalid, or not implemented", args.part)
	}

	if args.fetch {
		if args.input != "" {
			log.Fatalf("input and fetch arguments are mutually exclusive")
		}
		fetched, err := aoc.Fetch(args.day)
		if err != nil {
			log.Fatal(err)
		}
		args.input = fetched
	}

	if args.input == "" {
		log.Fatalf("Input file is required")
	}

	solution, err := aoc.Run(args.input, solver)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Solution: ", solution)
}
