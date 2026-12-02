package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cabal Interrogator — Creature — Zombie Wizard {1}{B}, 1/1 (Scourge, S82
// older-set gap d026, #5608):
//
//	"{X}{B}, {T}: Target player reveals X cards from their hand and you
//	 choose one of them. That player discards that card. Activate only as a
//	 sorcery."
//
// Thieving Sprite's reveal-X-and-pick flow, as an activated ability: X is
// the one paid for the activation, the target player picks which X cards to
// reveal (CR 701.20), the Interrogator's controller chooses one and its owner
// discards it. An empty hand or an X of 0 reveals nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "769ae101-73cc-4ac5-8f46-8af8e7de6581",
		Name:         "Cabal Interrogator",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:        "{X}{B}, {T}: Target player reveals X cards from their hand and you choose one of them. That player discards that card. Activate only as a sorcery.",
			Cost:         effects.Plus(effects.ManaCost("{X}{B}"), effects.TapCost()),
			SorcerySpeed: true,
			Targets:      effects.TargetPlayer("target player"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				target := effects.TargetedPlayer(ctx)
				if target == uuid.Nil {
					return nil
				}
				return cabalInterrogatorReveal.Ask(ctx, target, ctx.X())
			},
		}},
	})
}

// cabalInterrogatorReveal is the shared reveal-X-and-pick flow. Both keys are
// on-disk identities: never renamed, never reused.
var cabalInterrogatorReveal = effects.NewRevealFromHandPick("Cabal Interrogator", "discards",
	"choose-cards/cabal-interrogator-reveal", "choose-cards/cabal-interrogator-discard",
	func(ctx *effects.Context, owner, card uuid.UUID) error {
		return ctx.Game.DiscardCardsKeyedForEffect(owner, []uuid.UUID{card}, ctx.Source(), game.KeyedTail{})
	})
