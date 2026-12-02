package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Unstoppable Ash — Creature — Treefolk Warrior {3}{G}, 5/5 (Morningtide, S82 OLD, #5592):
//
//	"Trample
//	 Champion a Treefolk or Warrior (When this enters, sacrifice it unless you
//	 exile another Treefolk or Warrior you control. When this leaves the
//	 battlefield, that card returns to the battlefield.)
//	 Whenever a creature you control becomes blocked, it gets +0/+5 until end
//	 of turn."
//
// The champion helper with either type naming the permanent to exile, and
// Somberwald Alpha's becomes-blocked watch over each creature its controller
// controls (the Ash included), one trigger per blocked creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4c0fa2f9-721e-45ac-ad74-68ad2523c658",
		Name:            "Unstoppable Ash",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			unstoppableAshChampion.Trigger("Unstoppable Ash"),
			effects.On(game.EventBecomesBlocked, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.IsCreature() && c.Controller == source.Controller
			}, "Unstoppable Ash — the blocked creature gets +0/+5 until end of turn", unstoppableAshPump),
		},
	})
}

// unstoppableAshChampion is the champion pick, keyed. An on-disk key: never
// renamed, never reused.
var unstoppableAshChampion = effects.NewChampionOfEither("Unstoppable Ash", "Treefolk", "Warrior", "choose-cards/s82-old-d061-unstoppable-ash-champion", game.TailRef{})

func unstoppableAshPump(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil || item.Trigger.Event.CardID == uuid.Nil {
		return nil
	}
	id := item.Trigger.Event.CardID
	if !effects.OnBattlefield(g, id) {
		return nil
	}
	if o := item.Trigger.Object; o != nil && g.ObjectEpochForEffect(id) != o.Ref().Epoch {
		return nil
	}
	return effects.BoostUntilEOT{Target: id, Toughness: 5, Label: "Unstoppable Ash — +0/+5"}.Apply(effects.NewContext(g, item))
}
