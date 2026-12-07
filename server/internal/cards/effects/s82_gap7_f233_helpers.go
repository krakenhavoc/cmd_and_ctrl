package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_gap7_f233_helpers.go — GAP7 batch f233 (S82 #6479).

// AddTheCreatureTypeOnce is the layer 4 body of "<these> are creatures in
// addition to their other types" (a Spacecraft at its last charge counter,
// Karn's noncreature artifacts): the creature type is appended once, so the
// object is a real creature to combat, targeting and the state-based actions
// (CR 205.1b, ADR 0039).
func AddTheCreatureTypeOnce(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
	for _, t := range c.Types {
		if t == "Creature" {
			return
		}
	}
	c.Types = append(c.Types, "Creature")
}
