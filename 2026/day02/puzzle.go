package day02

import "strings"

var waypoints = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func Part1(input string) int {
	return totalDistance(strings.Split(input, ""))
}

func Part2(input string) int {
	return longestDistance(strings.Split(input, ""))
}

func distance(a, b string) int {
	if a == b {
		return 6
	}
	return (waypoints[b] - waypoints[a] + 6) % 6
}

func totalDistance(path []string) (total int) {
	for i, curr := 0, "r"; i < len(path); i++ {
		total += distance(curr, path[i])
		curr = path[i]
	}
	return total
}

func frequencies(path []string) map[string]int {
	freq := make(map[string]int)
	for _, p := range append(path, "r") {
		freq[p]++
	}
	return freq
}

func longestDistance(path []string) (maxDist int) {
	freqs := frequencies(path)
	for _, freq := range freqs {
		maxDist += (freq - 1) * 6
	}

	for curr := "r"; len(freqs) > 0; {
		delete(freqs, curr)
		dist, next := 0, ""
		for color := range freqs {
			if d := distance(curr, color); d > dist {
				dist, next = d, color
			}
		}
		maxDist += dist
		curr = next
	}

	return maxDist
}
