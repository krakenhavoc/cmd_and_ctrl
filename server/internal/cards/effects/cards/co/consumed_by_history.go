package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Consumed by History — Sorcery {1}{R} (Alchemy: Secrets of Strixhaven, S82
// GAP7 f130, #6479):
//
//	"Until end of turn, whenever a nontoken creature dies, it perpetually gains
//	 unearth {5}.
//	 Consumed by History deals 3 damage to each creature."
//
// The first sentence is a CR 603.7 "whenever … this turn" delayed trigger
// (DelayedOnEvent with Repeats), set up before the damage so the creatures the
// damage kills are caught. Each nontoken creature of any player that dies
// perpetually gains a bundle this card registers (ADR 0093) that holds Unearth
// {5}, an activated ability that works from a graveyard (an AbilityGrant with
// Zone, read for a card off the battlefield: game/perpetual_entry.go), and so
// can be unearthed the same turn or later. A card that has left the graveyard
// by the time the trigger resolves is a new object and gets nothing (CR 400.7).
//
// No simplification.
func init() {
	const key = "consumed-by-history/unearth-5"
	body := game.SimpleDelayedBody("consumed-by-history/grant-unearth", func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		for _, id := range ctx.PayloadCards() {
			if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
				continue
			}
			if err := effects.PerpetuallyModifyCard(ctx, id, game.GrantAbilitiesMod(key)); err != nil {
				return err
			}
		}
		return nil
	})
	dies := game.DelayedCondition("dies/a-nontoken-creature", func(ev game.Event, _ *game.DelayedTrigger, g *game.Game, _ game.EffectParams) bool {
		dead, ok := effects.DiedCreature(ev, g)
		return ok && !dead.IsToken()
	})
	effects.Register(effects.Spec{
		OracleID:     "57fb51a2-9702-4d49-9fd7-ac59319607dd",
		Name:         "Consumed by History",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 3}},
		Grants: []effects.AbilityGrant{{
			Key:       key,
			Zone:      game.ZoneGraveyard,
			Activated: []effects.ActivatedAbility{effects.Unearth("{5}")},
			Text:      "Unearth {5}",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if err := (effects.DelayedOnEvent{
				Label:     "Consumed by History — it perpetually gains unearth {5}",
				On:        []game.EventKind{game.EventLTB},
				Condition: dies,
				Body:      body,
				Repeats:   true,
			}).Apply(ctx); err != nil {
				return err
			}
			return effects.DamageEachMatching(ctx, effects.Creature(), 3)
		},
	})
}
