package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Princess Snowfall — Legendary Snow Creature — Human Noble {4}{W}{R}, 4/4
// (Unknown Event, S82 GAP7 f202, #6479):
//
//	"When Princess Snowfall enters the battlefield and at the beginning of your
//	 upkeep, create a token that's a copy of Seven Dwarves. When you do, each
//	 Dwarf you control deals 1 damage to any target."
//
// Seven Dwarves is a card outside the game, so the token copies its printed
// template from the C2 catalog (CR 707.2, the card's copiable values; as
// Garth One-Eye's copy is built from the card database). The trigger is one
// ability with two conditions (Mystic Barrier's shape). "When you do" is the
// reflexive trigger (CR 603.12): it is made only when the token was created, is
// targeted as it goes on the stack, and counts the Dwarves you control as it
// resolves, the new token included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "15e7c155-a6d2-494b-970d-583f0e270eed",
		Name:         "Princess Snowfall",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventETB, game.EventBeginUpkeep}, effects.ThisEntersOrYourUpkeep,
				"Princess Snowfall — create a token that's a copy of Seven Dwarves; when you do, each Dwarf you control deals 1 damage to any target",
				effects.S82Gap7SnowfallCopy),
		},
	})
}
