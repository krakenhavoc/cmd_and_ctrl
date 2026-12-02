package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rakdos Augermage — Creature — Human Wizard {B}{B}{R}, 3/2 (Dissension, S82
// gap batch d074, #5598):
//
//	"First strike
//	 {T}: Reveal your hand and discard a card of target opponent's choice. Then
//	 that player reveals their hand and discards a card of your choice.
//	 Activate only as a sorcery."
//
// Two revealed-hand picks, one after the other (ADR 0116): first your hand is
// revealed and the target opponent chooses the card you discard
// (QueueDiscardFromRevealedHand with the opponent as the chooser and you as the
// player who reveals); the continuation then reveals the opponent's hand and
// you choose the card they discard. The second half runs even when your hand
// was empty ("Then"), and an opponent with an empty hand reveals nothing and
// discards nothing (CR 609.3). The target is checked as the ability resolves
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1e267dbd-b009-4e98-bfef-19f8558cde29",
		Name:            "Rakdos Augermage",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Activated: []effects.ActivatedAbility{{
			Label:        "{T}: Reveal your hand and discard a card of target opponent's choice. Then that player reveals their hand and discards a card of your choice. Activate only as a sorcery.",
			Cost:         effects.TapCost(),
			Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
			SorcerySpeed: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				opp, ok := effects.FirstLegalPlayerTarget(ctx)
				if !ok {
					return nil
				}
				_, err := g.RevealedHandPickForEffect(game.RevealedHandDiscard{
					Chooser:    opp,
					FromPlayer: item.Controller,
					Source:     item.SourceCardID,
					Count:      1,
					Reason:     "Rakdos Augermage — choose a card from the revealed hand to discard",
					Label:      "card",
					Then:       rakdosAugermageSecondHalf,
				})
				return err
			},
		}},
	})
}

// rakdosAugermageSecondHalf is "Then that player reveals their hand and
// discards a card of your choice": the Augermage's controller, who was the
// player discarding in the first pick, now chooses from the opponent's hand.
var rakdosAugermageSecondHalf = effects.RevealedPickThen("revealed-pick/gap5-d074-rakdos-augermage-second-half", func(ctx *effects.Context, pick game.RevealedPick) error {
	ctx.Game.QueueDiscardFromRevealedHand(game.RevealedHandDiscard{
		Chooser:    pick.FromPlayer,
		FromPlayer: pick.Chooser,
		Source:     pick.Source,
		Count:      1,
		Reason:     "Rakdos Augermage — choose a card from the revealed hand to discard",
		Label:      "card",
	})
	return nil
})
