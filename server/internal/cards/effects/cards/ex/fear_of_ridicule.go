package cardsex

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fear of Ridicule — Enchantment Creature — Nightmare {1}{B}{B}, 2/3 (Alchemy:
// Duskmourn remix, S82 GAP7 f203, #6479):
//
//	"Enchantment creatures you control have menace.
//	 Whenever one or more enchantment creatures you control deal combat damage
//	 to a player, exile a random creature card from that player's library.
//	 Create a token that's a copy of that card, except it's a 1/1 enchantment
//	 creature."
//
// The menace is an anthem over the enchantment creatures you control. The
// trigger is once per player damaged in a combat damage step (CR 603.2c). The
// card is chosen by the keyed pick stream among the creature cards of that
// player's library; the token is made only if it really reached exile. Its card
// types become Enchantment Creature (the copied card's subtypes that no longer
// fit go, CR 205.3d) and its power and toughness 1/1 (CR 707.9b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "826ecbcf-ce78-46b0-9320-0db9f23ed7e8",
		Name:         "Fear of Ridicule",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.Labelled(effects.B16GrantKeywords(func(target *game.Card, g *game.Game, source *game.Card) bool {
				return effects.B16CreaturesYouControl(target, g, source) && target.IsEnchantment()
			}, "menace"), "Enchantment creatures you control have menace."),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer(effects.Enchantment(),
				"Fear of Ridicule — exile a random creature card from that player's library; create a token that's a copy of it, except it's a 1/1 enchantment creature",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					ids := effects.RandomLibraryCards(ctx, ctx.Trigger().Event.Target, func(c game.Card) bool { return c.IsCreature() }, 1)
					if len(ids) == 0 {
						return nil
					}
					return effects.ExileTarget{Target: ids[0], ThenTail: ctx.ItemTail(fearOfRidiculeExiled)}.Apply(ctx)
				}))),
		},
	})
}

// fearOfRidiculeExiled is the copy, made only when the card reached exile. An
// on-disk key.
var fearOfRidiculeExiled = effects.ExileThenTokenCopyTail("exile-then-token-copy/fear-of-ridicule", func(_ *effects.Context) func(t *game.Card) {
	return func(t *game.Card) {
		v := game.PrintedValues{TypeLine: t.TypeLine}
		_, _, subs := game.ParseTypeLine(v.TypeLine)
		v.SetCardTypes("Enchantment", "Creature")
		for _, s := range subs {
			if !slices.Contains([]string{"Equipment", "Vehicle"}, s) {
				v.AddSubtype(s)
			}
		}
		t.TypeLine = v.TypeLine
		t.Power, t.Toughness = 1, 1
		t.VariableToughness = false
		t.PrintedPTKnown = true
	}
})
