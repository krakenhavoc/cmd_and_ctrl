package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_seam11_05_helpers.go — S82 GAP11 seam S11-05 (#6479).

// CounterKindsOn is the counter kinds a permanent holds, in a fixed order
// (the list RemoveACounterOrSacrificeThis offers).
func CounterKindsOn(c game.Card) []string { return counterKindsOn(c) }
