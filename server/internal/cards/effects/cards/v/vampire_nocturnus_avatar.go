package cardsv

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vampire Nocturnus Avatar — Vanguard (MTGO Vanguard, hand -1, life -2):
//
//	"Play with the top card of your library revealed.
//	 As long as the top card of your library is black, black creatures you
//	 control get +2/+1."
//
// A reveal and a layer 7c static of a vanguard, working from its owner's
// command zone (CR 902.7, ADR 0232). The reveal is Spec.LibraryTopVisible
// (CR 401.5), which the engine now reads from a player's command zone as well
// as from the battlefield (game/library_top.go). The bonus is Vampire
// Nocturnus' own, read live: the top card's color is its own as a card in a
// library (CR 202.2), an empty library has none, and a change of the top card
// re-evaluates it at once. It reaches every black creature its owner controls,
// the color read after layer 5 (CR 613.1e). No simplification.
func init() {
	black := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target.IsCreature() && target.Controller == source.Controller &&
			slices.Contains(target.EffectiveColors(), "B") && vampireNocturnusAvatarTopIsBlack(g, source.Controller)
	}
	anthem := effects.B16Anthem(black, 2, 1)
	anthem.Label = "As long as the top card of your library is black, black creatures you control get +2/+1."
	effects.Register(effects.Spec{
		OracleID:          "9427c8eb-0312-49f3-b351-5396b4e0dc0c",
		Name:              "Vampire Nocturnus Avatar",
		Completeness:      effects.CompletenessFull,
		LibraryTopVisible: game.LibraryTopRevealed,
		Static:            []game.StaticAbility{anthem},
	})
}

// vampireNocturnusAvatarTopIsBlack reads the top card of the player's library.
func vampireNocturnusAvatarTopIsBlack(g *game.Game, player uuid.UUID) bool {
	p := g.PlayerByIDForEffect(player)
	if p == nil || p.Library == nil {
		return false
	}
	top, err := p.Library.Top()
	if err != nil {
		return false
	}
	return slices.Contains(top.EffectiveColors(), "B")
}
