package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Higure, the Still Wind Avatar — Vanguard (MTGO Vanguard, hand -1, life
// +3):
//
//	"Whenever a nontoken creature you control deals combat damage to an
//	 opponent, choose a creature card at random from your library, reveal
//	 that card, put it into your hand, then shuffle."
//
// A triggered ability of a vanguard (CR 902.7, ADR 0232), one per creature
// that deals the damage. The random pick is the seek pick (S7-03, the
// keyed pick stream); the card is revealed to the table, put into the hand,
// and the library is shuffled whether or not a creature card was found.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9e3e8fdf-7c88-4080-861a-0e87cbc7d068",
		Name:         "Higure, the Still Wind Avatar",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, effects.ANontokenCreatureYouControlDealtCombatDamageToAnOpponent,
				"Higure, the Still Wind Avatar — a creature card at random from your library into your hand, then shuffle",
				effects.Do(effects.Instruction(higureAvatarTakeACreature), effects.ShuffleLibrary{})),
		},
	})
}

// higureAvatarTakeACreature chooses a creature card at random from the
// controller's library, reveals it and puts it into their hand.
func higureAvatarTakeACreature(ctx *effects.Context) error {
	me := ctx.Controller()
	ids := effects.SeekPick(ctx, me, func(c game.Card) bool { return c.IsCreature() }, 1)
	if len(ids) == 0 {
		return nil
	}
	if err := (effects.RevealCards{Player: me, Cards: ids, Reason: "Higure, the Still Wind Avatar — reveal a creature card chosen at random"}).Apply(ctx); err != nil {
		return err
	}
	return ctx.Game.TakeFromLibraryToHandKeyedForEffect(me, ids, game.KeyedTail{})
}
