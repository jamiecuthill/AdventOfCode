package main

import (
	"bufio"
	"os"
	"strings"
	"testing"

	"gotest.tools/v3/assert"
)

const example2 = ``

func TestPart1Example(t *testing.T) {
	assert.Equal(t, Part1(bufio.NewScanner(strings.NewReader("obbvb"))), 16)
	assert.Equal(t, Part1(bufio.NewScanner(strings.NewReader("roygbv"))), 11)
	assert.Equal(t, Part1(bufio.NewScanner(strings.NewReader("vbgyor"))), 30)
	assert.Equal(t, Part1(bufio.NewScanner(strings.NewReader("vvvvvv"))), 35)
}

func TestWalk(t *testing.T) {
	assert.Equal(t, walk(0, 'o'), 1)
	assert.Equal(t, walk(0, 'y'), 2)
	assert.Equal(t, walk(0, 'g'), 3)
	assert.Equal(t, walk(0, 'b'), 4)
	assert.Equal(t, walk(0, 'v'), 5)
	assert.Equal(t, walk(1, 'y'), 1)
	assert.Equal(t, walk(1, 'g'), 2)
	assert.Equal(t, walk(1, 'b'), 3)
	assert.Equal(t, walk(1, 'v'), 4)
	assert.Equal(t, walk(2, 'v'), 3)
	assert.Equal(t, walk(2, 'r'), 4)
	assert.Equal(t, walk(2, 'o'), 5)
	assert.Equal(t, walk(0, 'r'), 6)
	assert.Equal(t, walk(2, 'y'), 6)
}

func TestPart1(t *testing.T) {
	f, err := os.Open("input")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	input := bufio.NewScanner(f)

	assert.Equal(t, Part1(input), 3397)
}

func TestNext(t *testing.T) {
	assert.Equal(t, next('r', ""), "r")
	assert.Equal(t, next('r', "r"), "rr")
	assert.Equal(t, next('r', "yr"), "rry")
	assert.Equal(t, next('r', "yb"), "rby")
	assert.Equal(t, next('r', "ybryb"), "rrbbyy")
	assert.Equal(t, next('o', "b"), "ob")
	assert.Equal(t, next('o', "bv"), "ovb")
}

func TestNextUnmatchedFallback(t *testing.T) {
	assert.Equal(t, next('r', "x"), "rx")
	assert.Equal(t, next('v', "xz"), "vxz")
	assert.Equal(t, next('x', "y"), "xy")
}

func TestPart2Example(t *testing.T) {
	assert.Equal(t, Part2(bufio.NewScanner(strings.NewReader("rybryb"))), 32)
}

func TestPart2(t *testing.T) {
	f, err := os.Open("input")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	input := bufio.NewScanner(f)

	assert.Equal(t, Part2(input), 5515)
}
