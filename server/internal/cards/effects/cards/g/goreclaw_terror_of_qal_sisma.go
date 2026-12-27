package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goreclaw, Terror of Qal Sisma — Legendary Creature — Bear {3}{G},
// 4/3:
//
//	"Creature spells you cast with power 4 or greater cost {2} less to
//	 cast.
//	 Whenever Goreclaw attacks, each creature you control with power 4
//	 or greater gets +1/+1 and gains trample until end of turn."
//
// The cost half reads the spell's own power as its cost is determined
// (CR 601.2f), with a `*` power's characteristic-defining ability applied
// (CR 208.2a, 604.3: Ashaya, Lumra). What would raise the power once it is
// on the battlefield, counters included, doesn't count. The
// combat half is a CR 611.2c one-shot: the affected set — creatures
// you control with power 4+ — is locked at the moment the trigger
// resolves, via BoostUntilEOT and GrantKeywordUntilEOT sharing one
// Match predicate, so a creature pumped to 4 power BY this trigger
// does not retroactively qualify for it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "befb211f-37ca-4083-98d4-9ff1f28be3f2",
		Name:         "Goreclaw, Terror of Qal Sisma",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.DeclaresDiscount(effects.CostsLess(2, "Creature spells you cast with power 4 or greater cost {2} less to cast.",
				effects.YourSpell(), effects.CreatureSpell(), goreclawSpellPowerAtLeast4()),
				game.SpellDiscount{Amount: 2, TypeWords: "Creature", MinPower: 4}),
		},
		Triggered: []game.TriggeredAbility{
			// #6608: declared, so a bot that expects Goreclaw's attack
			// sees the Hydra it pumps as an 8/8 trampler.
			effects.TriggerWithPurpose(effects.WheneverThisAttacks("Goreclaw, Terror of Qal Sisma — pump and trample for power-4 creatures",
				goreclawAttackEffect), game.Purpose{
				Fires:            game.FiresSelfAttacks,
				TeamPump:         &game.Pump{Power: 1, Toughness: 1, Keywords: []string{"trample"}},
				TeamPumpMinPower: 4,
			}),
		},
	})
}

// goreclawSpellPowerAtLeast4 reads the spell's power off the battlefield:
// printed, or what its own characteristic-defining ability says.
func goreclawSpellPowerAtLeast4() effects.CostPredicate {
	return func(q game.CostQuery) bool { return q.Game.PowerAnywhereForEffect(q.Card) >= 4 }
}

// goreclawPowerAtLeast4 is the battlefield-side twin: "each creature
// you control with power 4 or greater" (CR 611.2c, checked once as
// the trigger resolves).
func goreclawPowerAtLeast4() effects.CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.CurrentPower() >= 4 }
}

func goreclawAttackEffect(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	match := effects.And(effects.Creature(), effects.YouControl(), goreclawPowerAtLeast4())
	if err := (effects.BoostUntilEOT{
		Match: match,
		Power: 1, Toughness: 1,
		Label: "Goreclaw, Terror of Qal Sisma — +1/+1",
	}).Apply(ctx); err != nil {
		return err
	}
	return effects.GrantKeywordUntilEOT{
		Match:    match,
		Keywords: []string{"trample"},
		Label:    "Goreclaw, Terror of Qal Sisma — trample",
	}.Apply(ctx)
}
