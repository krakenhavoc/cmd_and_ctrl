package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Emperor Apatzec Intli IV — Legendary Creature — Human Noble {R}{G}{W},
// 3/4 (Alchemy: Outlaws of Thunder
// Junction, S82 GAP7 f128, #6479):
//
//	"Whenever another creature enters under your control, that creature
//	 perpetually gains haste if its power is 4 or greater. If its toughness is
//	 4 or greater, you gain 4 life. If its mana value is 4 or greater, seek a
//	 creature card."
//
// All three conditions read the creature as the trigger resolves, with its
// perpetual changes and any counters it entered with. Haste is a perpetual
// keyword of the card (it keeps it in every zone); the seek is S7-03's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8539dbe6-02f2-4c7a-8caf-8ea4a7934b45",
		Name:         "Emperor Apatzec Intli IV",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, Gap7F128AnotherCreatureEntered,
				"Emperor Apatzec Intli IV — that creature perpetually gains haste if its power is 4 or greater; if its toughness is 4 or greater, you gain 4 life; if its mana value is 4 or greater, seek a creature card",
				Gap7F128ApatzecBody),
		},
	})
}

// Gap7F128AnotherCreatureEntered is "whenever another creature enters under
// your control".
func Gap7F128AnotherCreatureEntered(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := effects.EnteredUnderYourControl(ev, source, g, true)
	return ok && c.IsCreature()
}

// Gap7F128ApatzecBody is the three sentences, each against the creature that
// entered as it is now.
func Gap7F128ApatzecBody(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	id := item.Trigger.Event.CardID
	it, ok := ctx.TriggerSubjectInfo()
	if !ok {
		return nil
	}
	if it.Power >= 4 && !ctx.IsNewTriggerSubject(id) {
		if err := effects.NothingIfGone(g.GainKeywordPerpetuallyForEffect(id, "haste")); err != nil {
			return err
		}
	}
	if it.Toughness >= 4 {
		if err := (effects.GainLife{Amount: 4}).Apply(ctx); err != nil {
			return err
		}
	}
	if it.ManaValue >= 4 {
		return effects.Seek{N: 1, Match: effects.Gap7CreatureCard}.Apply(ctx)
	}
	return nil
}
