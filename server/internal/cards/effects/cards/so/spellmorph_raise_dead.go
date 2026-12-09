package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spellmorph Raise Dead — Instant {B} (Mystery Booster 2 Commander playtest
// card, S82 GAP11 k009, seam S11-09):
//
//	"Return target creature card from your graveyard to your hand.
//	 Spellmorph {B} (You may cast this card face down as a 2/2 creature for
//	 {3}. Cast it any time for its spellmorph cost.)"
//
// Spellmorph (effects.Spellmorph) is two offers. The face-down cast is
// morph's (CR 702.37c): a 2/2 creature spell with no name or text, cast at
// a creature's timing (CR 708.4), for {3}; the permanent it becomes has no
// way face up, because the card is an instant (CR 701.40g). The other is
// the cast of that face-down permanent's card from the battlefield, as this
// instant, for {B}, at any time its controller could cast an instant
// (game/cast_from_battlefield.go): the card leaves the battlefield for the
// stack as the spell (CR 601.2a, its face revealed, CR 708.9), choosing its
// target then. Cast from the hand it is an ordinary instant for {B}.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "d8f5c632-48d2-416a-9bdd-59f9b8bcd212",
		Name:             "Spellmorph Raise Dead",
		Completeness:     effects.CompletenessFull,
		Purpose:          game.Purpose{Answers: game.AnswerValue},
		Targets:          effects.TargetCardInGraveyard("target creature card from your graveyard", effects.YouOwn(), effects.Creature()),
		CastableZones:    []game.ZoneKind{game.ZoneBattlefield},
		AlternativeCosts: effects.Spellmorph("{B}"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ReturnLegalGraveyardTargetsToHand(ctx)
		},
	})
}
