package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Konda's Hatamoto — Creature — Human Samurai {1}{W}, 1/2 (Champions of
// Kamigawa, #5603):
//
//	"Bushido 1
//	 As long as you control a legendary Samurai, this creature gets +1/+2 and
//	 has vigilance."
//
// Bushido is the shared trigger (CR 702.45a). The condition is Kithkin
// Greatheart's two statics (a layer 7c pump and a layer 6 keyword grant) over
// a legendary creature of the Samurai type among your permanents, re-read on
// every recompute; the Hatamoto itself is not legendary, so it never counts
// for itself. "Samurai" is a word of the card's text (CR 612.2).
//
// No simplification.
func init() {
	const name = "Konda's Hatamoto"
	cond := func(target *game.Card, g *game.Game, source *game.Card) bool {
		samurai := source.TextSubtype("Samurai")
		return effects.SelfCreature(target, g, source) &&
			effects.CountPermanentsYouControl(g, source, func(o *game.Card) bool {
				return o.IsCreature() && o.IsLegendary() && o.HasSubtypeWord(samurai)
			}) > 0
	}
	const label = "As long as you control a legendary Samurai, this creature gets +1/+2 and has vigilance."
	pump := game.StaticAbility{
		Label:     label,
		Layer:     game.Layer7PT,
		SubLayer:  game.SubLayer7C_Modify,
		AppliesTo: cond,
		Apply:     effects.PumpBy(1, 2),
	}
	grant := effects.KeywordGrant(cond, "vigilance")
	grant.Label = label
	effects.Register(effects.Spec{
		OracleID:     "6c076776-f497-4abf-ab06-f551768cffae",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.Bushido(1, name)},
		Static:       []game.StaticAbility{pump, grant},
	})
}
