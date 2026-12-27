package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kaboom! — Sorcery {4}{R} (Onslaught, S82 gap batch d046, #5610):
//
//	"Choose any number of target players or planeswalkers. For each of them, reveal
//	 cards from the top of your library until you reveal a nonland card, Kaboom!
//	 deals damage equal to that card's mana value to that player or planeswalker,
//	 then you put the revealed cards on the bottom of your library in any order."
//
// Each target in turn (CR 608.2c): reveal until a nonland card (a library with
// none reveals it all and deals nothing), damage equal to its mana value, then the
// revealed cards go to the bottom in an order you choose before the next target is
// handled. A target that is illegal on resolution is skipped (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c92802ff-484c-4d55-aba4-c3a000264113",
		Name:         "Kaboom!",
		Purpose:      game.Purpose{EmptyWhen: game.EmptyWithoutTargets},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayerOrPlaneswalker().WithCount(0, 0),
		OnResolve:    kaboomResolve,
	})
}

// kaboomResolve runs the first target's reveal and damage; the rest follow from the
// ordering prompt's continuation.
func kaboomResolve(_ *game.StackItem, ctx *effects.Context) error {
	var ids []uuid.UUID
	for _, t := range ctx.LegalTargets() {
		ids = append(ids, t.ID)
	}
	return kaboomNext(ctx, ids)
}

// kaboomNext runs one target's reveal and damage and hands the rest on: reveal until
// a nonland card, damage equal to its mana value, the revealed cards on the bottom
// in any order, and only then the next target.
func kaboomNext(ctx *effects.Context, rest []uuid.UUID) error {
	if len(rest) == 0 {
		return nil
	}
	target, rest := rest[0], rest[1:]
	you := ctx.Controller()
	run, hit := effects.RevealUntil(ctx, you, func(c game.Card) bool { return !c.IsLand() }, "Kaboom! — reveal until a nonland card")
	if hit != uuid.Nil {
		if c, ok := ctx.Game.LookupCardForEffect(hit); ok {
			if mv := c.ManaValue(); mv > 0 {
				if err := (effects.DealDamage{Source: ctx.Source(), Target: target, Amount: mv}).Apply(ctx); err != nil {
					return err
				}
			}
		}
	}
	left := effects.CardsStillInALibrary(ctx.Game, run)
	if len(left) == 0 {
		return kaboomNext(ctx, rest)
	}
	return effects.PutInLibraryInAnyOrder{
		Chooser:   you,
		Cards:     left,
		From:      game.ZoneLibrary,
		Placement: game.LibraryPlaceBottom,
		Label:     "Kaboom! — put the revealed cards on the bottom of your library in any order",
		ThenTail:  effects.WithCarry(ctx.ItemTail(kaboomThen), rest...),
	}.Apply(ctx)
}

// kaboomThen is the rest of Kaboom! once one target's cards are on the bottom: the
// next target. An on-disk key: never renamed, never reused. It is registered in
// init because it and kaboomNext refer to each other.
var kaboomThen game.TailRef

func init() {
	kaboomThen = effects.CardTail("then/old-d046-kaboom-next-target", func(ctx *effects.Context, o game.TailOutcome) error {
		return kaboomNext(ctx, o.Tail.Carry)
	})
}
