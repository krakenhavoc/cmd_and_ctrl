package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cogwork Tracker — Artifact Creature — Dog Construct {4}, 4/4
// (Conspiracy, #5557):
//
//	"Reveal this card as you draft it and note the player who passed it
//	 to you.
//	 This creature attacks each combat if able.
//	 This creature attacks a player you noted for cards named Cogwork
//	 Tracker each combat if able."
//
// The draft notes the player who passed the pack, by draft seat
// (internal/draft, #6102, CR 905.2b); a Tracker opened from its drafter's
// own pack was passed by nobody and notes no one. At the table the note
// names the player of that draft seat, if they are here
// (AttacksANotedPlayerEachCombat). Both requirements are counted by CR
// 508.1d, so the Tracker attacks the noted player when it can, any
// player or planeswalker when it can't. Outside a draft nobody was
// noted and only the first requirement binds (#5724's blank value).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c60ba5e9-dbfa-441b-a96f-9cc7fdfd2d76",
		Name:         "Cogwork Tracker",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.AttacksEachCombat(),
			effects.AttacksANotedPlayerEachCombat("Cogwork Tracker"),
		},
	})
}
