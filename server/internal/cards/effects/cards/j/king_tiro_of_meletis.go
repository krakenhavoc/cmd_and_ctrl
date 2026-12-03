package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// King Tiro of Meletis — Legendary Creature — Human Soldier {G}{U}, 1/3
// (Mystery Booster playtest, S82 GAP7 batch f238, seam S7-22, #6479):
//
//	"Slayers of Agnomakhos — You may have Tiro as your commander alongside
//	 Kynaios.
//	 Vigilance
//	 At the beginning of your end step, you and target opponent each search
//	 your library for a basic land card, put it onto the battlefield tapped,
//	 then shuffle."
//
// Slayers of Agnomakhos is a deck-construction rule (CR 903.3a): the deck
// checker pairs Tiro with King Kynaios of Meletis as two commanders
// (deck/commander_variants.go).
//
// The trigger is read as printed: both searches are of YOUR library (Tiro's
// controller's). You search first and put your find onto the battlefield
// tapped; then the target opponent searches the same library (Bribery's
// LibraryOwner shape) and puts their find onto the battlefield tapped. The
// opponent put it there, so they control it (CR 110.2); you still own it
// (CR 108.3). The library is shuffled once, after both. The opponent's
// search waits for yours to settle (one Do), so the two never pick the
// same card, and a target no longer legal searches nothing (CR 608.2b).
// Each search may find nothing (CR 701.23b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "025ceb73-5b00-4ac8-a20b-1126505fab68",
		Name:            "King Tiro of Meletis",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Triggered: []game.TriggeredAbility{
			tiroTrigger(effects.Targeting(effects.AtYourEndStep("King Tiro of Meletis — you and target opponent each search your library for a basic land card, put it onto the battlefield tapped, then shuffle",
				effects.Do(
					effects.Instruction(func(ctx *effects.Context) error {
						return effects.SearchLibrary{
							Player:        ctx.Controller(),
							Predicate:     effects.IsBasicLand,
							Dest:          game.ZoneBattlefield,
							Limit:         1,
							TappedOnEntry: true,
							Source:        ctx.Source(),
							Reason:        "King Tiro of Meletis — search your library for a basic land card",
						}.Apply(ctx)
					}),
					effects.Instruction(func(ctx *effects.Context) error {
						opp, ok := effects.FirstLegalPlayerTarget(ctx)
						if !ok {
							return ctx.Game.ShuffleLibraryForEffect(ctx.Controller())
						}
						return effects.SearchLibrary{
							Player:        opp,
							LibraryOwner:  ctx.Controller(),
							Predicate:     effects.IsBasicLand,
							Dest:          game.ZoneBattlefield,
							Limit:         1,
							TappedOnEntry: true,
							Shuffle:       true,
							Source:        ctx.Source(),
							Reason:        "King Tiro of Meletis — search that player's library for a basic land card",
						}.Apply(ctx)
					}),
				)),
				effects.TargetPlayer("target opponent", effects.Opponent()))),
		},
	})
}

// tiroTrigger declares the trigger's Purpose: it puts one land onto the
// battlefield under your control (ADR 0126).
func tiroTrigger(t game.TriggeredAbility) game.TriggeredAbility {
	t.Purpose = game.Purpose{Lands: 1}
	return t
}
