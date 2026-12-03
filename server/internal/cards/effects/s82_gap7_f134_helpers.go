package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f134_helpers.go — shared pieces for GAP7 batch f134, the Alchemy
// heist cards (S82, #6479, seam S7-05; heist.go is the seam).

// HeistDiscardThen is "discard a card, then heist target opponent's library"
// (Impetuous Lootmonger, Axavar, Fate Thief): the discard is the controller's
// choice, and the heist waits for it (CR 608.2c). A hand with no card
// discards nothing and the heist still happens.
func HeistDiscardThen(name string) Effect {
	return Do(Instruction(func(ctx *Context) error {
		ctx.Game.QueueDiscardChoiceForEffect(game.DiscardPrompt{
			Player:   ctx.Controller(),
			Source:   ctx.Source(),
			N:        1,
			Question: name + " — discard a card",
		})
		return nil
	}), Heist{})
}

// HeistTargetOpponent is the target of "heist target opponent's library".
func HeistTargetOpponent() *game.TargetSpec {
	return TargetPlayer("target opponent", Opponent())
}

// HeistSpellYouDontOwn is "a spell you don't own" for "whenever you cast a
// spell you don't own": the cast spell's owner is not its caster, so a
// heisted card cast from exile counts.
func HeistSpellYouDontOwn() CardPredicate { return SocB30SpellYouDontOwn() }

// GrantedAltCostZeroNotOwnedMV3OnceEachTurn is Grenzo, Crooked Jailer's
// offer key. An on-disk identity: never renamed, never reused.
const GrantedAltCostZeroNotOwnedMV3OnceEachTurn = "granted-zero-not-owned-mv3-once-each-turn"

// PayZeroForASpellYouDontOwnMV3OnceEachTurn is Grenzo, Crooked Jailer's
// static: "Once each turn, you may pay {0} rather than pay the mana cost for
// a spell you cast that you don't own with mana value 3 or less." Free, so X
// is 0 (CR 107.3b); from any zone the spell is cast from; the limit is per
// Grenzo and spent as the spell becomes cast. "You don't own" is the
// caster, read by the engine beside the filter (NotOwnedByHolder).
func PayZeroForASpellYouDontOwnMV3OnceEachTurn() game.GrantedAlternativeCost {
	three := 3
	return game.GrantedAlternativeCost{
		Offer: game.AlternativeCost{
			Key:   GrantedAltCostZeroNotOwnedMV3OnceEachTurn,
			Label: "Pay {0} rather than pay this spell's mana cost",
		},
		Spells:       game.PermissionFilter{NotOwnedByHolder: true},
		MaxManaValue: &three,
		OnceEachTurn: true,
	}
}

// YouControlANonlandPermanentYouDontOwn is Weave the Nightmare's "If you
// control a nonland permanent you don't own as you cast this spell, you may
// choose two instead", read at announce (CR 601.2b).
var YouControlANonlandPermanentYouDontOwn = game.ModeCondition("you-control-a-nonland-permanent-you-dont-own", func(g *game.Game, you uuid.UUID) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == you && c.Owner != you && !c.IsLand() {
			return true
		}
	}
	return false
})
