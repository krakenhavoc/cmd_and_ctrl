package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Companion of the Wilds — {5} Legendary Creature — Beast Noble, 3/3
// (Unknown Event playtest, S82 GAP10 seam S10-03, #6479):
//
//	"Old Companion — Your starting deck contains only cards from WOE, WOC,
//	 and playtest cards. (You may cast this from outside the game if this
//	 is companion without paying {3} first.)
//	 When The Companion of the Wilds enters the battlefield, create a Food
//	 token, a 1/1 black Rat creature token with "This creature can't
//	 block," and a Royal role token attached to a creature you control."
//
// Old Companion is two halves. The deck condition is judged by the
// printing each deck row names (internal/deck/companion_old.go: Wilds of
// Eldraine, its Commander set, and Scryfall's playtest promo type). The
// cast is Spec.OldCompanion: while the card waits outside the game as its
// owner's revealed companion, they may cast it from there at its normal
// timing and for its mana cost (game/companion_old.go); the {3} special
// action that puts it into their hand stays on offer beside it.
//
// The entry trigger makes the three tokens in the order printed: the Food
// and the Rat (WOE's printed tokens), then the Royal Role attached to a
// creature its controller controls, chosen as it resolves (not a target),
// the new Rat and the Companion among the choices. The Role is made once
// the Food and Rat are, through the creation's keyed tail, so a creation
// paused on a replacement-ordering question still offers the Rat.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "83e89b97-c83f-4db8-8940-d8b533fe2391",
		Name:         "The Companion of the Wilds",
		Completeness: effects.CompletenessFull,
		OldCompanion: true,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("The Companion of the Wilds — create a Food token, a 1/1 black Rat creature token with \"This creature can't block,\" and a Royal Role token attached to a creature you control",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return g.CreateTokensKeyedForEffect(game.TokenCreation{
						Controller: item.Controller,
						Source:     ctx.Source(),
						Groups: []game.TokenGroup{
							{Template: ctx.TextToken(effects.FoodToken()), Count: 1},
							{Template: ctx.TextToken(effects.CantBlockRatToken()), Count: 1},
						},
					}, ctx.Tail(companionOfTheWildsRole))
				}),
		},
	})
}

// companionOfTheWildsRole is the Royal Role once the Food and the Rat are
// made. An on-disk key: never renamed, never reused.
var companionOfTheWildsRole = effects.CardTail("then/the-companion-of-the-wilds-royal-role", func(ctx *effects.Context, _ game.TailOutcome) error {
	return effects.RoleOnACreatureYouControl(ctx, effects.RoleRoyal, "The Companion of the Wilds — choose a creature you control to attach the Royal Role token to")
})
