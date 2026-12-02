package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bronze Bombshell — Artifact Creature — Construct {4}, 4/1 (Dissension, S82 OLD
// gap d070, #5598):
//
//	"When a player other than this creature's owner controls it, that player
//	 sacrifices it. If the player does, this creature deals 7 damage to the
//	 player."
//
// A state trigger (CR 603.8: "when a player other than its owner controls it"
// is a state, not an event), so it fires however the controller came to be
// someone else: gained control, or entered under another player's control. The
// condition is the controller differing from the owner; the effect makes the
// controller sacrifice it, and only when that sacrifice happened (the keyed
// SacrificePermanent.ThenTail) the Bombshell, by last-known information, deals 7
// damage to that player. The trigger resolves for the player who controlled the
// Bombshell when it triggered (item.Controller), not for its owner.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "45754ecb-1da7-4d03-b98f-7c13dc2d4119",
		Name:         "Bronze Bombshell",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenState("Bronze Bombshell — that player sacrifices it; if they do, it deals 7 damage to them",
				func(_ *game.Game, source *game.Card, controller uuid.UUID) bool {
					return controller != uuid.Nil && source.Owner != uuid.Nil && controller != source.Owner
				}, bronzeBombshellEffect),
		},
	})
}

func bronzeBombshellEffect(g *game.Game, item *game.StackItem) error {
	if !effects.SourceIsStillThisPermanent(g, item) {
		return nil
	}
	ctx := effects.NewContext(g, item)
	return effects.SacrificePermanent{Target: item.SourceCardID, ThenTail: ctx.ItemTail(bronzeBombshellSacrificed)}.Apply(ctx)
}

var bronzeBombshellSacrificed = effects.CardTail("then/s82-old-d070-bronze-bombshell-sacrificed", func(ctx *effects.Context, o game.TailOutcome) error {
	if !effects.OneWentThisWay(o) {
		return nil
	}
	return effects.DealDamage{Source: ctx.Source(), Target: ctx.Controller(), Amount: 7}.Apply(ctx)
})
