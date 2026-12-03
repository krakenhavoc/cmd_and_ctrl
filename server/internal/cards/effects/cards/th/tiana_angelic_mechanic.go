package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tiana, Angelic Mechanic — Legendary Creature — Angel Artificer {1}{R}{W},
// 3/2 (Alchemy: Dominaria United, S82 GAP7 f120, #6479):
//
//	"Flying
//	 When Tiana, Angelic Mechanic or another legendary creature you control
//	 crews a Vehicle, that Vehicle perpetually gets +1/+0."
//
// The crew event fires once for each creature tapped to pay (ADR 0186), so a
// crew by two legendary creatures triggers twice. The Vehicle is the object it
// was as the creature tapped (CR 400.7): one that has since gone does nothing.
//
// No simplification.
func init() {
	t := effects.WhenThisCrewsOrSaddles("Tiana, Angelic Mechanic — that Vehicle perpetually gets +1/+0", true, false,
		func(g *game.Game, item *game.StackItem) error {
			id, ok := effects.CrewedOrSaddledObject(g, item)
			if !ok {
				return nil
			}
			return effects.PerpetuallyModifyCard(effects.NewContext(g, item), id, game.ModifyPTMod(1, 0))
		})
	t.AppliesTo = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if source == nil {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.IsCreature() && c.Controller == source.Controller && c.HasSupertype("Legendary")
	}
	effects.Register(effects.Spec{
		OracleID:        "b34fc81a-ac7b-4c11-bb43-a99cc6a39b8e",
		Name:            "Tiana, Angelic Mechanic",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered:       []game.TriggeredAbility{t},
	})
}
