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
	var b strings.Builder
	for input.Scan() {
		b.WriteString(input.Text())
	}
	line := b.String()

	var dist int
	for _, head := range line {
		dist += walk(dist%len(pattern), head)
	}

	return dist
}

func walk(start int, target rune) int {
	ti := strings.IndexByte(pattern, byte(target))
	d := (ti - start + len(pattern)) % len(pattern)
	if d == 0 {
		d = len(pattern)
	}
	return d
}

func circular(i, d int) int {
	return ((i-d)%len(pattern) + len(pattern)) % len(pattern)
}

func next(head rune, tail string) string {
	seq, _ := nextSeq(nil, head, tail)
	return string(seq)
}

// nextSeq appends the sequence produced by next's ordering to dst and returns
// it together with the walking distance over that sequence.
func nextSeq(dst []byte, head rune, tail string) ([]byte, int) {
	if len(tail) == 0 {
		return append(dst, byte(head)), walk(0, head)
	}

	t := []byte(tail)
	n := len(t)
	var pos [len(pattern)]int
	for i := range pos {
		pos[i] = n
	}
	for i := n - 1; i >= 0; i-- {
		if pi := strings.IndexByte(pattern, t[i]); pi >= 0 {
			pos[pi] = i
		}
	}

	advance := func(ci int) {
		p := pos[ci] + 1
		for p < n && t[p] != pattern[ci] {
			p++
		}
		pos[ci] = p
	}

	var dist int
	d := 0
	hb := byte(head)
	front := 0
	for {
		delta := walk(d, rune(hb))
		dist += delta
		d = (d + delta) % len(pattern)
		dst = append(dst, hb)
		for front < n && t[front] == 0 {
			front++
		}
		if front == n {
			return dst, dist
		}

		fi := strings.IndexByte(pattern, hb)
		matched := false
		for d2 := 0; d2 < len(pattern); d2++ {
			ci := circular(fi, d2)
			if p := pos[ci]; p < n {
				hb = t[p]
				t[p] = 0
				advance(ci)
				matched = true
				break
			}
		}
		if !matched {
			hb = t[front]
			t[front] = 0
		}
	}
}

func Part2(input *bufio.Scanner) int {
	var b strings.Builder
	for input.Scan() {
		b.WriteString(input.Text())
	}
	line := b.String()

	_, dist := nextSeq(nil, rune(line[0]), line[1:])
	return dist
}
