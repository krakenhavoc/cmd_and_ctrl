package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sprouting Phytohydra — Creature — Plant Hydra {4}{G}, 0/2 (Dissension, S82 gap
// batch d075, #5598):
//
//	"Defender (This creature can't attack.)
//	 Whenever this creature is dealt damage, you may create a token that's a
//	 copy of this creature."
//
// One trigger each time the Phytohydra is dealt damage, however many sources
// deal it at once (ThatMuchDamage, ADR 0108), asked as "you may" as it resolves
// (CR 603.5): Mist-Syndicate Naga's token copy of the source, which has the
// trigger too, so the copies multiply. The copy is of the creature as it last
// existed if the damage killed it (CR 707.2, 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "66847507-f8bb-4266-bd6e-a91c0baf0000",
		Name:            "Sprouting Phytohydra",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Purpose:         game.Purpose{Tokens: 1, CreatureTokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.PaysWhenDamaged(effects.WithAtBatchEnd(effects.Optional(effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.B35SelfWasDealtDamage(ev, source)
			}, "Sprouting Phytohydra — create a token that's a copy of this creature",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateTokenCopy{Controller: item.Controller, Copy: item.SourceCardID, N: 1}.Apply(effects.NewContext(g, item))
				}),
				"Sprouting Phytohydra — create a token that's a copy of this creature?"), effects.ThatMuchDamage())),
		},
	})
}
