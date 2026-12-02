package main

import (
	"bufio"
	"cmp"
	"flag"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	var path = flag.String("input", "", "Input file path")

	flag.Parse()

	file, err := os.Open(*path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	counts := make(map[int]int)
	for scanner.Scan() {
		line := scanner.Text()
		value, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}
		counts[value]++
	}

	sorted := slices.SortedFunc(maps.Keys(counts), func(a, b int) int { return cmp.Compare(counts[b], counts[a]) })

	if len(sorted) < 3 {
		log.Fatal("Not enough unique values")
	}
	out := sorted[0] * sorted[1] * sorted[2]

	fmt.Println(out)
}
