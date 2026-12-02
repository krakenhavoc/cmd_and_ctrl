package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Auntie's Snitch — Creature — Goblin Rogue {2}{B}, 3/1 (Morningtide, #5592):
//
//	"This creature can't block.
//	 Prowl {1}{B} (You may cast this for its prowl cost if you dealt combat
//	 damage to a player this turn with a Goblin or Rogue.)
//	 Whenever a Goblin or Rogue you control deals combat damage to a player,
//	 if this card is in your graveyard, you may return this card to your
//	 hand."
//
// Aesthir Glider's can't-block restriction and Enigma Thief's prowl (the gate
// reads this card's own types, Goblin and Rogue). The graveyard trigger is
// Bridge from Below's: one per Goblin or Rogue that dealt the damage, "you" the
// card's owner (CR 108.4), an intervening "if" the card is still in the
// graveyard as the very same object (CR 603.4, 400.7), and the "you may" asked
// as it resolves (CR 603.5).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "d2964a68-36d9-4b05-8f34-540969b410bf",
		Name:             "Auntie's Snitch",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Prowl("{1}{B}")},
		Static:           []game.StaticAbility{effects.RestrictSelf(game.CantBlock)},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.InterveningIf(effects.CondThisInYourGraveyard{}, effects.InGraveyard(effects.On(game.EventDealDamage, auntiesSnitchGoblinOrRogueDealtDamage,
				"Auntie's Snitch — return this card to your hand", effects.ReturnThisCardFromYourGraveyardToHand))),
				"Auntie's Snitch — return this card to your hand?"),
		},
	})
}

// auntiesSnitchGoblinOrRogueDealtDamage is "a Goblin or Rogue you control
// deals combat damage to a player": the dealer is a creature the card's owner
// controls with either type, read as words of the card's text.
func auntiesSnitchGoblinOrRogueDealtDamage(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if !effects.CombatDamageToPlayerBy(ev, source.Controller, g) {
		return false
	}
	dealer, ok := g.LookupCardForEffect(ev.Source)
	return ok && (dealer.HasSubtype(source.TextSubtype("Goblin")) || dealer.HasSubtype(source.TextSubtype("Rogue")))
}
