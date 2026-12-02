package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mercurial Kite — Creature — Bird {3}{U}, 2/2 (Scourge, S82 older-set gap d028,
// #5608):
//
//	"Flying
//	 Whenever this creature deals combat damage to a creature, tap that
//	 creature. That creature doesn't untap during its controller's next untap
//	 step."
//
// One trigger for each creature it damages, recording that creature as the
// object it was (CR 400.7). It taps it and marks it to skip its controller's
// next untap step (Labyrinth Minotaur's mark).
//
// No simplification.
func init() {
	const label = "Mercurial Kite — tap that creature; it doesn't untap during its controller's next untap step"
	t := effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToACreature, label,
		func(g *game.Game, item *game.StackItem) error {
			obj := item.Params.Object
			if obj.ID == uuid.Nil || !effects.OnBattlefield(g, obj.ID) || g.ObjectEpochForEffect(obj.ID) != obj.Epoch {
				return nil
			}
			ctx := effects.NewContext(g, item)
			if err := (effects.TapTarget{Target: obj.ID}).Apply(ctx); err != nil {
				return err
			}
			return effects.DoesntUntapNextUntapStep{Targets: []uuid.UUID{obj.ID}, Label: label}.Apply(ctx)
		})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = effects.DamagedCreatureRef(g, ev.Target)
		return item
	}
	effects.Register(effects.Spec{
		OracleID:        "92f2a27d-3ec6-445c-9962-96b099f793ee",
		Name:            "Mercurial Kite",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered:       []game.TriggeredAbility{t},
	})
}
