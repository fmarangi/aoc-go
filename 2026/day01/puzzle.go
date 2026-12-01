package day01

import (
	"slices"
	"strings"

	"github.com/fmarangi/aoc-go/utils"
)

func Part1(input string) int {
	ids := utils.Ints(strings.Fields(input))
	freqs := make(map[int]int)
	for _, id := range ids {
		freqs[id]++
	}

	vals := make([]int, 0, len(freqs))
	for val := range freqs {
		vals = append(vals, val)
	}

	slices.SortFunc(vals, func(a, b int) int {
		return freqs[b] - freqs[a]
	})

	return vals[0] * vals[1] * vals[2]
}

func Part2(input string) int {
	ids := utils.Ints(strings.Fields(input))
	freqs := make(map[int]int)
	for _, id := range ids {
		freqs[id]++
	}

	vals := make([]int, 0, len(freqs))
	for val := range freqs {
		vals = append(vals, val)
	}

	slices.SortFunc(vals, func(a, b int) int {
		return freqs[a] - freqs[b]
	})

	return vals[0] * vals[1] * vals[2]
}
