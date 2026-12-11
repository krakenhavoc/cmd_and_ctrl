package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Reweave — Instant — Arcane {5}{U} (Champions of Kamigawa, S82 OLD gap batch d116,
// #5603):
//
//	"Target permanent's controller sacrifices it. If the player does, they reveal
//	 cards from the top of their library until they reveal a permanent card that
//	 shares a card type with the sacrificed permanent, put that card onto the
//	 battlefield, then shuffle.
//	 Splice onto Arcane {2}{U}{U}"
//
// The sacrifice is Monkey Cage's (SacrificePermanent with an "if you do" tail, told
// whether the permanent really left). The tail then reveals from that player's
// library until a permanent card sharing a card type with the permanent as it last
// existed (SharesACardTypeWith, a token being no card, CR 108.2), puts it onto the
// battlefield under that player's control (Proteus Staff), and shuffles the player's
// library whether or not a card was found. The splice is Wear Away's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "744d6daa-2f93-43e1-88c0-0d9d5f9d111b",
		Name:         "Reweave",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Splice:       effects.SpliceOntoArcane("{2}{U}{U}"),
		Targets:      effects.TargetPermanent("target permanent"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			player, ok := effects.ControllerOfTarget(ctx, id)
			if !ok {
				return nil
			}
			return effects.SacrificePermanent{
				Target:   id,
				ThenTail: effects.WithCarry(ctx.ItemTail(reweaveSacrificed), player),
			}.Apply(ctx)
		},
	})
}

// reweaveSacrificed is the "if the player does": told the permanent that was
// sacrificed (nothing when it was not), it reveals from the sacrificing player's
// library until a permanent card shares a card type with it, puts that card onto the
// battlefield and shuffles. An on-disk key: never renamed, never reused.
var reweaveSacrificed = effects.CardTail("then/s82-gap5-d116-reweave-sacrificed", func(ctx *effects.Context, o game.TailOutcome) error {
	if !effects.OneWentThisWay(o) {
		return nil
	}
	sacrificed, player := o.IDs[0], effects.TailCarry0(o)
	info, ok := ctx.Game.LastKnownPermanentForEffect(sacrificed)
	if !ok || player == uuid.Nil {
		return nil
	}
	run, hit := effects.RevealUntil(ctx, player, func(c game.Card) bool { return effects.IsPermanentCard(c) && effects.SharesACardTypeWith(info, c) },
		"Reweave — reveal until a permanent card that shares a card type with the sacrificed permanent")
	return ctx.Game.PutByEnteringPlayerForEffect(func() error {
		return effects.PutFromLibraryOntoBattlefield{
			Player:   player,
			Cards:    run,
			Match:    func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return hit != uuid.Nil && c.InstanceID == hit },
			All:      true,
			ThenTail: effects.ThenShuffle,
		}.Apply(ctx)
	})
})
