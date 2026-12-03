package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Third Little Pig — Creature — Boar {1}{B/G}, 2/2 (Alchemy: Wilds of
// Eldraine, S82 GAP7 f133, #6479):
//
//	"Whenever you conjure one or more other cards, Third Little Pig
//	 perpetually gets +1/+1. This ability also triggers if this card is in
//	 your graveyard."
//
// One batch of conjures is one trigger (CR 603.2c, Crescendo Conductor's
// shape). "Other cards" is automatic: a conjure announces each card before it
// lands, so the Pig, wherever it is conjured, is not yet there to see its own
// arrival. The
// change is the card's own (S7-04), made from the battlefield and from the
// graveyard (CR 113.6; the owner is "you" there, CR 108.4).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9ed5d67f-f976-4a67-98ed-df91c640cd74",
		Name:         "Third Little Pig",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatch(effects.Gap7PerpetualSelfWhere(game.EventConjured,
				func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return ev.Kind == game.EventConjured && ev.Actor == source.Controller
				},
				"Third Little Pig — this creature perpetually gets +1/+1",
				[]game.Mod{game.ModifyPTMod(1, 1)}, game.ZoneGraveyard)),
		},
	})
}
