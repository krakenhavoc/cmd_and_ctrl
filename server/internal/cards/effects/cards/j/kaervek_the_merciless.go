package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kaervek the Merciless — Legendary Creature — Human Shaman {5}{B}{R},
// 5/4 (EDHREC rank 2577):
//
//	"Whenever an opponent casts a spell, Kaervek deals damage equal to
//	 that spell's mana value to any target."
//
// The table's tax collector. b15OpponentCastSpell is the condition;
// the mana value is read off the stack as the trigger fires (CR
// 202.3e — game.(*Game).ManaValueForEffect, so a spell cast for X = 5 hits for its
// full cost) and carried on the item's Params, because the spell may
// have resolved or been countered by the time the trigger does — so
// the amount is computed once at trigger (Build) time and read back
// at resolution rather than re-derived from a spell that may be gone.
// The controller picks any target as the trigger goes on the stack;
// Kaervek is the damage source, so its colour is what a prevention
// check sees. A zero-mana-value spell (a land is not a spell; a
// Mox is) triggers and deals nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c7b72d38-0aa0-4e17-9dd5-9276d7cb21ec",
		Name:         "Kaervek the Merciless",
		Completeness: effects.CompletenessFull,
		// #7213: the trigger's target takes the cast spell's mana value in
		// damage, which the bot reads to price only what that damage kills.
		// #8273: it fires on each spell an opponent casts, so a caster
		// reads the damage its own cast may take.
		Triggered: []game.TriggeredAbility{effects.TriggerWithPurpose(game.TriggeredAbility{
			Watches: []game.EventKind{game.EventCast},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B15OpponentCastSpell(ev, source, g)
			},
			Targets: effects.TargetAny(),
			Key:     "Kaervek the Merciless — deal damage equal to that spell's mana value to any target",
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
				amount := 0
				if spell, ok := g.LookupCardForEffect(ev.CardID); ok {
					amount, _ = g.ManaValueForEffect(spell)
				}
				item := game.NewTriggeredItem(source, "Kaervek the Merciless — deal damage equal to that spell's mana value to any target")
				item.Params.Amount = amount
				return item
			},
			Effect: effects.DealAmountFromParamsToFirstTarget,
		}, game.Purpose{
			Fires:   game.FiresOpponentCast,
			Targets: game.ForTargets(game.TargetPurpose{Slot: 0, DamageIsCastMV: true}),
		})},
	})
}
