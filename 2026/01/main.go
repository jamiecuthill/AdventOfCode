package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"
)

var part = flag.Int("part", 1, "Run part 1 or part 2?")

func main() {
	flag.Parse()

	start := time.Now()
	defer func() {
		fmt.Println(time.Since(start))
	}()

	f, err := os.Open("input")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	input := bufio.NewScanner(f)

	switch *part {
	case 1:
		fmt.Println(Part1(input))
	case 2:
		fmt.Println(Part2(input))
	}
}

func Part1(input *bufio.Scanner) int {
	var counts = make(map[int]int)
	var keys = make([]int, 0)

	keys = parse(input, counts, keys)

	sort.SliceStable(keys, func(i, j int) bool {
		return counts[keys[i]] > counts[keys[j]]
	})

	return keys[0] * keys[1] * keys[2]
}

func parse(input *bufio.Scanner, counts map[int]int, keys []int) []int {
	for input.Scan() {
		line := input.Text()
		id, _ := strconv.Atoi(line)
		if _, ok := counts[id]; !ok {
			keys = append(keys, id)
		}
		counts[id]++
	}

	return keys
}

func Part2(input *bufio.Scanner) int {
	var counts = make(map[int]int)
	var keys = make([]int, 0)

	keys = parse(input, counts, keys)

	sort.SliceStable(keys, func(i, j int) bool {
		return counts[keys[i]] < counts[keys[j]]
	})

	return keys[0] * keys[1] * keys[2]
}
