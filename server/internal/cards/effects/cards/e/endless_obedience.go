package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Endless Obedience — Sorcery {4}{B}{B} (Duel Decks: Ajani vs. Nicol Bolas, S82
// gap batch c014, #5555):
//
//	"Convoke (Your creatures can help cast this spell. Each creature you tap
//	 while casting this spell pays for {1} or one mana of that creature's
//	 color.)
//	 Put target creature card from a graveyard onto the battlefield under your
//	 control."
//
// Convoke is the real tap cost (Bennie Bracks's). The return is Necromantic
// Summons's, without the counters: a target that left its graveyard in response
// does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "312a831a-5da9-4a22-9974-f2d90ae3eb75",
		Name:         "Endless Obedience",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Targets: game.ForTargets(effects.Reanimates(0)), Answers: game.AnswerValue},
		TapCost:      effects.Convoke(),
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
			return ctx.Game.ReturnFromGraveyardWithCountersKeyedForEffect(id, item.Controller, false, nil, game.KeyedTail{})
		},
	})
}
