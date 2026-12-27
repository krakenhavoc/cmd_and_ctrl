package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Naughty // Nice — split card (Holiday Hijinks, S82 gap7 batch f044, #6479):
//
//	Naughty {1}{B}{B} Sorcery: "Search another target player's library for a card and put that card
//	 into your hand. Then shuffle that player's library."
//	Nice {1}{W}{W} Sorcery: "Search your library for a card and put it into another target player's
//	 hand. Then shuffle your library."
//
// Each half is an ADR 0034 face (Naughty under the bare oracle ID, Nice under "#1"). Naughty is
// Bribery's search of another player's library. Nice searches the caster's own library; a card is
// always put into its OWNER's hand (CR 400.3), so the card the caster owns reaches the caster's hand
// and the target is only what the spell needs to resolve (CR 608.2b: with its one target gone it does
// nothing).
//
// No simplification.
func init() {
	const oracle = "e51d8b31-17f6-417b-a9f5-f5da5ec534dd"
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Naughty",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Targets:      effects.TargetPlayer("another target player", effects.AnotherPlayer()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			victim, ok := effects.FirstLegalPlayerTarget(ctx)
			if !ok {
				return nil
			}
			return effects.SearchLibrary{
				Player:       ctx.Controller(),
				LibraryOwner: victim,
				Dest:         game.ZoneHand,
				Limit:        1,
				Shuffle:      true,
				Reason:       "Naughty — search another target player's library for a card",
			}.Apply(ctx)
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#1",
		Name:         "Nice",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{SearchesLibrary: true, Tutors: 1},
		Targets:      effects.TargetPlayer("another target player", effects.AnotherPlayer()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if _, ok := effects.FirstLegalPlayerTarget(ctx); !ok {
				return nil
			}
			return effects.SearchLibrary{
				Player:  ctx.Controller(),
				Dest:    game.ZoneHand,
				Limit:   1,
				Shuffle: true,
				Reason:  "Nice — search your library for a card",
			}.Apply(ctx)
		},
	})
}
