package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Battletide Alchemist — Creature — Kithkin Cleric {3}{W}{W}, 3/4 (Morningtide,
// #5592):
//
//	"If a source would deal damage to a player, you may prevent X of that
//	 damage, where X is the number of Clerics you control."
//
// An optional prevention (CR 615, a "may" replacement the Alchemist's
// controller answers each time) that takes X off the damage any source would
// deal to any player, X counted as the damage would be dealt: damage of X or
// less is prevented entirely, larger damage loses X. With no Cleric it never
// applies, so it asks nothing. "Cleric" is a word of the card's text and a
// changeling counts.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4867cc47-de84-4958-b1de-4a0a5050210e",
		Name:         "Battletide Alchemist",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches:         []game.EventKind{game.EventDealDamage},
			Prevention:      true,                          // CR 615.1a
			PreventionNames: game.PreventionNamesRecipient, // CR 801.13b
			Optional:        true,
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				return src != nil && ev.Kind == game.RepEventDamage && ev.DamageAmount > 0 &&
					g.PlayerByIDForEffect(ev.DamageTarget) != nil && oldD056Clerics(g, src) > 0
			},
			Replace:    oldD056PreventXReplace(),
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
			Label:      "Battletide Alchemist — prevent X of that damage, where X is the number of Clerics you control",
			RowLabel:   "You may prevent X of the damage that would be dealt to a player, where X is the number of Clerics you control.",
		}},
	})
}

// oldD056Clerics is the number of Clerics the source's controller controls.
func oldD056Clerics(g *game.Game, src *game.Card) int {
	return effects.CountControlled(g, src.Controller, func(c game.Card) bool { return c.HasSubtype(src.TextSubtype("Cleric")) })
}

// oldD056PreventXReplace is the Replace of the Alchemist's prevention: it only
// changes the event it is handed, taking X off the damage, where X is read from
// the board as the damage would be dealt (a read, not an additional effect, so
// CR 615.12's split between Replace and Then is not at stake). Built by a call
// for the reason Shield of the Avatar's is: the prevention census reads literals.
func oldD056PreventXReplace() func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) error {
	return func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) error {
		x := oldD056Clerics(g, src)
		if ev.DamageAmount <= x {
			ev.Cancel()
			return nil
		}
		ev.DamageAmount -= x
		return nil
	}
}
