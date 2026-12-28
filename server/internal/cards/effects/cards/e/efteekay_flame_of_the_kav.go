package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Efteekay, Flame of the Kav — Legendary Creature — Kavu Soldier {4}{R}{G},
// 4/2 (Unknown Event, S82 gap7 f056, #6479):
//
//	"Eminence — As long as Efteekay is in the command zone or on the
//	 battlefield, other Kavu spells you cast cost {1} less to cast.
//	 Whenever Efteekay or another Kavu you control enters, it deals damage
//	 equal to its power to target creature."
//
// The eminence line is The Ur-Dragon's cost form (ADR 0140) with Kavu. The
// trigger works from the battlefield only, for Efteekay and any Kavu that
// enters under its controller's control; the damage is the entering Kavu's, as
// its power is as the trigger resolves (its last-known power if it has gone,
// CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "04e26fd7-e236-40c3-af05-7749c664ab56",
		Name:         "Efteekay, Flame of the Kav",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.Eminence(effects.CostsLess(1, "Eminence — other Kavu spells you cast cost {1} less to cast.",
				effects.YourSpell(), effects.OtherSpellOfCreatureType("Kavu"))),
		},
		Triggered: []game.TriggeredAbility{
			// #9829: the filter as data, for the trigger-order check.
			effects.WithEntrySubtypes(effects.WithEntryCreature(effects.Targeting(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && c.IsCreature() && c.HasSubtype(source.TextSubtype("Kavu"))
			}, "Efteekay, Flame of the Kav — the entering Kavu deals damage equal to its power to target creature",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					ctx := effects.NewContext(g, item)
					target, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					kavu := item.Trigger.Event.CardID
					power := 0
					if c, found := g.LookupCardForEffect(kavu); found && effects.OnBattlefield(g, kavu) {
						power = c.CurrentPower()
					} else if info, found := g.LastKnownPermanentForEffect(kavu); found {
						power = info.Power
					}
					if power <= 0 {
						return nil
					}
					return effects.DealDamage{Source: kavu, Target: target, Amount: power}.Apply(ctx)
				}), effects.TargetCreature("target creature")), true), true, "Kavu"),
		},
	})
}
