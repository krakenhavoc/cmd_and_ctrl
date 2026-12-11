package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Boisterous Clique — Creature — Faerie Warlock {1}{B}{B}, 3/1 (Alchemy):
//
//	"Flash
//	 Flying
//	 When this creature enters, look at all nonland cards in target
//	 player's hand. You may exile one of those cards. If you do, that
//	 player conjures a card named Mind Stone into their hand."
//
// The look is Word of Command's (only you see the hand) with Appetite for
// Brains' exile, optional; "if you do" is a card really exiled, and the
// conjure is for the TARGET player, who owns the new Mind Stone (ADR 0099
// amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ed4a531f-8402-4ee6-810e-f79724cf7dd7",
		Name:            "Boisterous Clique",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Boisterous Clique — look at all nonland cards in target player's hand; you may exile one; if you do, that player conjures a card named Mind Stone into their hand",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					player := effects.TargetedPlayer(ctx)
					if player == uuid.Nil {
						return nil
					}
					return effects.ChooseFromRevealedHand{
						Player:   player,
						Filter:   effects.Nonland(),
						Label:    "nonland card",
						Look:     true,
						Optional: true,
						Exile:    true,
						Then:     cliqueExiled,
					}.Apply(ctx)
				}), effects.TargetPlayer("target player")),
		},
	})
}

var cliqueConjure = effects.CheckConjure("Boisterous Clique", effects.Conjure{Names: []string{"Mind Stone"}, Zone: game.ZoneHand})

// cliqueExiled is "if you do": the target player conjures the Mind Stone.
// An on-disk key.
var cliqueExiled = effects.RevealedPickThen("revealed-pick/gap7-f033-boisterous-clique",
	func(ctx *effects.Context, pick game.RevealedPick) error {
		// The pick names the player whose hand it was: the target.
		player := pick.FromPlayer
		if len(pick.Chosen) == 0 || player == uuid.Nil {
			return nil
		}
		_, err := ctx.Game.ConjureForEffect(game.ConjureSpec{
			Player: player,
			Source: ctx.Source(),
			Names:  cliqueConjure.Names,
			Zone:   game.ZoneHand,
		})
		return err
	})
