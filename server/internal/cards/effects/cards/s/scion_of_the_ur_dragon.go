package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Scion of the Ur-Dragon — Legendary Creature — Dragon Avatar {W}{U}{B}{R}{G}, 4/4
// (Secret Lair Drop):
//
//	"Flying
//	 {2}: Search your library for a Dragon permanent card and put it into your
//	 graveyard. If you do, Scion of the Ur-Dragon becomes a copy of that card until end
//	 of turn. Then shuffle."
//
// Flying is printed. The ability searches for one Dragon permanent card (a creature,
// an enchantment or any other permanent type) and puts it into the graveyard
// (CR 701.23); only if a card was found does Scion become a copy of it, an
// until-end-of-turn copy effect (BecomeCopy, CR 707.2) of the card as it now is in the
// graveyard, with its own timestamp, and the library is shuffled whether or not
// anything was found. A Scion that has left, or come back as a new object, copies
// nothing (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b4031540-584b-4c8a-9e4e-d68ae5cdec5b",
		Name:            "Scion of the Ur-Dragon",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}: Search your library for a Dragon permanent card and put it into your graveyard. If you do, Scion of the Ur-Dragon becomes a copy of that card until end of turn. Then shuffle.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{2}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.SearchLibrary{
					Player:    ctx.Controller(),
					Predicate: func(c game.Card) bool { return c.IsPermanent() && c.HasSubtypeWord("Dragon") },
					Dest:      game.ZoneGraveyard,
					Limit:     1,
					Shuffle:   true,
					ThenTail:  ctx.ItemTail(scionFoundDragon),
					Source:    ctx.Source(),
					Reason:    "Scion of the Ur-Dragon — search your library for a Dragon permanent card and put it into your graveyard",
				}.Apply(ctx)
			},
		}},
	})
}

// scionFoundDragon is "if you do, Scion becomes a copy of that card until end of turn".
// An on-disk key: never renamed, never reused.
var scionFoundDragon = effects.CardTail("tail/scion-of-the-ur-dragon-found", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return effects.BecomeCopy{Targets: []uuid.UUID{ctx.Source()}, Of: o.IDs[0], Label: "Scion of the Ur-Dragon — becomes a copy of that card until end of turn"}.Apply(ctx)
})
