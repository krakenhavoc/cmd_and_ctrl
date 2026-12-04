package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fblthp: Completely, Utterly, Totally Lost — Plane — Secret Lair (Secret
// Lair planes, GAP7 seam S7-02, #6479):
//
//	"When you planeswalk to this plane and at the beginning of your upkeep,
//	 create a Map token. (...)
//	 Whenever chaos ensues, draw two cards, then discard two cards. Untap
//	 up to three lands."
//
// A plane (ADR 0216 slice 4). The first ability is one ability with two
// trigger conditions; the chaos ability is Frantic Search's body (the
// untap waits for the discard, CR 608.2c). "You" is the planar controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ec2f6e72-8a2b-44f0-8241-7fe29c601d96",
		Name:         "Fblthp: Completely, Utterly, Totally Lost",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Fblthp: Completely, Utterly, Totally Lost — create a Map token",
				effects.Do(effects.CreateToken{Template: effects.MapToken(), N: 1})),
			effects.WheneverChaosEnsues("Fblthp: Completely, Utterly, Totally Lost — draw two, discard two, untap up to three lands",
				effects.Do(
					effects.Instruction(func(ctx *effects.Context) error { return effects.LootOne(ctx.Game, ctx.Item, 2) }),
					effects.UntapUpToLands{N: 3, Question: "Fblthp: Completely, Utterly, Totally Lost — untap up to three lands"},
				)),
		},
	})
}
