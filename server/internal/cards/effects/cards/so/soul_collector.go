package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Soul Collector — Creature — Vampire {3}{B}{B}, 3/4 (Scourge, S82 gap batch
// d030, #5608):
//
//	"Flying
//	 Whenever a creature dealt damage by this creature this turn dies, return
//	 that card to the battlefield under your control.
//	 Morph {B}{B}{B}"
//
// Wight's condition (a creature it damaged this turn died, read as the objects
// they were, CR 400.7) with Minion's Return's effect: the card returns as a new
// object under its controller's control, and one that has left the graveyard
// since is nothing to return (CR 608.2b). The trigger is "whenever" and not a
// "may", so there is no choice.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "7b7b3a34-13ff-45d4-ad0d-ac4bad9d0581",
		Name:             "Soul Collector",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flying"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{B}{B}{B}")},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, died := effects.DiedCreature(ev, g)
				return died && ev.CardID != source.InstanceID && effects.DealtDamageByThisTurn(g, source.InstanceID, ev.CardID)
			}, "Soul Collector — return that card to the battlefield under your control", effects.Cmdr2B09ReturnTheEventCardUnderYourControl),
		},
	})
}
