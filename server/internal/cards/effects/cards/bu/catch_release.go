package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Catch // Release — split card (Dragon's Maze, #5564):
//
//	Catch — Sorcery {1}{U}{R}: "Gain control of target permanent until end of
//	        turn. Untap it. It gains haste until end of turn."
//	Release — Sorcery {4}{R}{W}: "Each player sacrifices an artifact, a
//	        creature, an enchantment, a land, and a planeswalker of their
//	        choice."
//	Fuse (You may cast one or both halves of this card from your hand.)
//
// Both halves register as ADR 0034 faces (Catch under the bare oracle ID,
// Release under "#1"); the fused cast is the engine's (ADR 0103,
// game/split_fuse.go), Catch then Release.
//
// Catch is Act of Aggression's theft (ThreatenTheTarget) on any permanent.
// Release is the multi-player slot choice (ADR 0230): in APNAP order each
// player chooses among the permanents they could sacrifice a different one
// for each of the five slots (an artifact creature is the artifact or the
// creature, not both), as many slots as their board can fill, and everything
// chosen is sacrificed at once.
//
// No simplification.
var releaseSlots = []game.SlotFits{effects.TypeSlot("artifact"), effects.TypeSlot("creature"), effects.TypeSlot("enchantment"), effects.TypeSlot("land"), effects.TypeSlot("planeswalker")}

// releaseLeg is a player's choice: a different permanent for each slot. An
// on-disk key.
var releaseLeg = effects.RegisterSlotLegRule("choose-cards/release-artifact-creature-enchantment-land-planeswalker", releaseSlots)

func init() {
	effects.Register(effects.Spec{
		OracleID:     "a7df5dc0-2564-4288-bc53-59affd896f79",
		Name:         "Catch",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Targets:      effects.TargetPermanent("target permanent"),
		OnResolve:    effects.ThreatenTheTarget("Catch"),
	})
	effects.Register(effects.Spec{
		OracleID:     "a7df5dc0-2564-4288-bc53-59affd896f79#1",
		Name:         "Release",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepNonlandPermanents, How: game.SweepSacrifice, Partial: true}},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			g := ctx.Game
			var legs []game.ChooseCardsPrompt
			for _, seat := range effects.ApnapLivingSeats(g) {
				leg, ok := effects.SlotLeg(seat, seat, item.SourceCardID,
					"Release — sacrifice an artifact, a creature, an enchantment, a land, and a planeswalker (a different permanent for each)",
					effects.SacrificablePermanentsOf(g, seat), releaseSlots, releaseLeg, game.ChooseSacrifice)
				if ok {
					legs = append(legs, leg)
				}
			}
			if len(legs) == 0 {
				return nil
			}
			return g.ChoosePermanentsInOrderSacrificeForEffect(item.SourceCardID, legs)
		},
	})
}
