package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Brazen Boarding — Sorcery {2}{U}{R} (Alchemy: Lost Caverns of Ixalan, Arena;
// S82 gap7 batch f209, #6479):
//
//	"Brazen Boarding deals 4 damage to target creature or planeswalker. If
//	 excess damage is dealt this way, conjure a card with mana value equal to
//	 that excess damage from Brazen Boarding's spellbook onto the battlefield.
//	 If that excess damage is 4 or greater, instead conjure a card named Admiral
//	 Beckett Brass onto the battlefield."
//
// The excess is CR 120.10's, read after the damage (Molten Impact's helper). The
// card of the checked-in spellbook (S7-18, spellbooks.go) with that mana value
// is read from its printed record; with none, nothing is conjured. Four or more
// conjures Admiral Beckett Brass instead.
//
// No simplification.
func init() {
	book := effects.CheckSpellbook("Brazen Boarding")
	effects.Register(effects.Spec{
		OracleID:     "123d002c-0004-4e0e-80f3-f0f9555201ac",
		Name:         "Brazen Boarding",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target creature or planeswalker", effects.Or(effects.Creature(), effects.Planeswalker())),
		Purpose:      effects.ForTargets(effects.DamageToTarget(0, 4)),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			excess, err := effects.S82MomB12DealDamageWithExcess(ctx, t.ID, 4)
			if err != nil || excess <= 0 {
				return err
			}
			if excess >= 4 {
				return effects.CheckConjure("Brazen Boarding", effects.Conjure{Names: []string{"Admiral Beckett Brass"}, Zone: game.ZoneBattlefield}).Apply(ctx)
			}
			names := effects.SpellbookCardsWithManaValue(book, excess)
			if len(names) == 0 {
				return nil
			}
			return effects.Conjure{Names: names, AtRandom: true, Zone: game.ZoneBattlefield}.Apply(ctx)
		},
	})
}
