package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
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

const pattern = "roygbv"

func Part1(input *bufio.Scanner) int {
	var line string
	for input.Scan() {
		line += input.Text()
	}

	var dist int
	for _, head := range line {
		dist += walk(dist%len(pattern), head)
	}

	return dist
}

func walk(start int, target rune) (delta int) {
	var j int = 0
	for i := start + 1; i < len(pattern); i++ {
		p := rune(pattern[i])
		if target == p {
			return (i - start)
		}
		j++
	}
	return j + walk(-1, target)
}

func circular(i, d int) int {
	if i-d < 0 {
		return len(pattern) - i - d
	}
	return i - d
}

func next(head rune, tail string) string {
	f := string(head)
	if len(tail) == 0 {
		return f
	}

	for d := 0; d < len(pattern); d++ {
		fi := strings.Index(pattern, f)
		k := pattern[circular(fi, d)]
		for i := range tail {
			if tail[i] == k {
				n := string(tail[0:i] + tail[i+1:])
				return f + next(rune(tail[i]), n)
			}
		}
	}

	return f + next(rune(tail[0]), tail[1:])
}

func Part2(input *bufio.Scanner) int {
	var line string
	for input.Scan() {
		line += input.Text()
	}

	new := next(rune(line[0]), line[1:])

	var dist int
	for _, head := range new {
		dist += walk(dist%len(pattern), rune(head))
	}

	return dist
}
