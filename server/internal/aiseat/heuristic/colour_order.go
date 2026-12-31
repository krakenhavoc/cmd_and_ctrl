package heuristic

import (
	"maps"
	"slices"
)

// colour_order.go: a colour fit sums its colours in a fixed order (#10419).
//
// A fit adds one fraction per colour a land makes, and Go ranges over a
// map in a different order each time. Float addition is not associative,
// so a land that makes all five colours priced 0.495 on one run and
// 0.49499999999999994 on the next. Copy Land's candidates on seed 19711100
// (m3c-creative-energy, round 5) tied at 1.495 up to that noise, and three
// runs of the same lockstep game copied Plains, Brushland and Forest. Every
// fit below ranges over byColour instead, so the same view gives the same
// sum, and a tie goes to the first option offered.

// byColour is the keys of a colour set in sorted order.
func byColour(m map[string]bool) []string {
	return slices.Sorted(maps.Keys(m))
}
