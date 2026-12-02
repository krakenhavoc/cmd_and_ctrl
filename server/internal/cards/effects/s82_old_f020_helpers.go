package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f020_helpers.go — "can't die" (Everlasting Lich, S82 gap7 batch
// f020).

// CantDieStatics are the two statics of "this creature can't die" that
// are not the keyword: "can't be sacrificed" and "doesn't go to the
// graveyard for having 0 toughness" (the reminder text reads: "This
// creature has indestructible, can't be sacrificed, and doesn't go to the
// graveyard for having 0 toughness"). The third part, indestructible, is
// the card's PrintedKeywords. All three are the creature's own abilities
// (CR 613.1f), so losing them lets it die again.
func CantDieStatics() []game.StaticAbility {
	return []game.StaticAbility{
		CantBeSacrificed(),
		{
			Label:     "Doesn't go to the graveyard for having 0 toughness.",
			Layer:     game.Layer6Ability,
			AppliesTo: SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.NoDeathAtZeroToughness = true
			},
		},
	}
}
