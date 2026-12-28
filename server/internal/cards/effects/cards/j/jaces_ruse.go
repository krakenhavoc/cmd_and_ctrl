package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jace's Ruse — Sorcery {3}{U}{U} (War of the Spark, #5520):
//
//	"Return up to two target creatures to their owner's hand. You may search
//	 your library and/or graveyard for a card named Jace, Arcane Strategist,
//	 reveal it, and put it into your hand. If you search your library this
//	 way, shuffle."
//
// The bounce is the shared up-to-N body (a target that has gone is skipped,
// CR 608.2b). The search is the and/or search (CR 701.23): the searcher
// answers which zones to look in first, the library is shuffled if and only
// if it was chosen, and the card may be left unfound.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "59cbed39-a07e-491e-a95a-adafe19eb652",
		Name:         "Jace's Ruse",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1, RemovesByBounce: true},
		Targets:      effects.TargetCreature("up to two target creatures").WithCount(0, 2),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := effects.BounceEachLegalTarget(ctx.Game, item); err != nil {
				return err
			}
			return effects.SearchLibrary{
				Player:        ctx.Controller(),
				Predicate:     func(c game.Card) bool { return c.Name == "Jace, Arcane Strategist" },
				Dest:          game.ZoneHand,
				Limit:         1,
				Reveal:        true,
				Shuffle:       true,
				Optional:      true,
				AlsoGraveyard: true,
				Reason:        "Jace's Ruse — you may search for a card named Jace, Arcane Strategist",
			}.Apply(ctx)
		},
	})
}
