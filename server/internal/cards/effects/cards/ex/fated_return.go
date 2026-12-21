package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fated Return — Instant {4}{B}{B}{B} (Born of the Gods, S82 gap batch c015,
// #5559):
//
//	"Put target creature card from a graveyard onto the battlefield under your
//	 control. It gains indestructible. If it's your turn, scry 2."
//
// Endless Obedience's return, then the three following sentences as one tail
// that runs once the card has landed: the creature gains indestructible with no
// duration, as the object that entered (pinned to it, so it ends if the creature
// leaves and comes back), and then, if it is the controller's turn as the spell
// resolves, they scry 2. A target that left its graveyard in response does
// nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0eeab568-9186-4813-87e7-9c1e6a7c76e7",
		Name:         "Fated Return",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Targets: game.ForTargets(effects.Reanimates(0)), Answers: game.AnswerMakesBlocker, Scry: 2},
		Targets:      effects.TargetCardInGraveyard("target creature card from a graveyard", effects.Creature()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			legal := ctx.LegalTargets()
			if len(legal) == 0 {
				return nil
			}
			id := legal[0].ID
			if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
				return nil
			}
			return ctx.Game.ReturnFromGraveyardWithCountersKeyedForEffect(id, item.Controller, false, nil, ctx.ItemTail(fatedReturnEntered))
		},
	})
}

// fatedReturnEntered is "It gains indestructible. If it's your turn, scry 2."
// An on-disk key: never renamed, never reused.
var fatedReturnEntered = effects.EnteredTail("fated-return/entered", func(ctx *effects.Context, entered uuid.UUID, _ game.TailOutcome) error {
	if entered != uuid.Nil {
		if err := (effects.ScopedEffectFor{
			Target:   entered,
			Mods:     []game.Mod{game.AddKeywordsMod("indestructible")},
			Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), entered),
			Label:    "Fated Return — it gains indestructible",
		}).Apply(ctx); err != nil {
			return err
		}
	}
	if !effects.IsYourTurn(ctx.Game, ctx.Controller()) {
		return nil
	}
	return effects.Scry{Player: ctx.Controller(), N: 2}.Apply(ctx)
})
