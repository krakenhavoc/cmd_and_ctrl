package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Finale of Devastation — Sorcery {X}{G}{G} (EDHREC rank ~360):
//
//	"Search your library and/or graveyard for a creature card with
//	 mana value X or less and put it onto the battlefield. If you
//	 search your library this way, shuffle. If X is 10 or more,
//	 creatures you control get +X/+X and gain haste until end of
//	 turn."
//
// A green finisher X-spell: a Craterhoof Behemoth stapled to a
// Chord-of-Calling-shaped tutor, once X clears 10.
//
// # The search covers both zones (#3217)
//
// SearchLibrary{AlsoGraveyard: true}: the picker offers the matching
// creature cards from the library and the graveyard together, marked
// by zone. "And/or" lets the player choose their zones, so the search
// may still find nothing even with a creature in the graveyard (it is a
// search for a stated quality, CR 701.23b). The zones are asked first
// (#4519): a player who chose the graveyard alone is never shown the
// library, which "If you search your library this way, shuffle" leaves
// unshuffled; one who chose the library sees its creatures and shuffles it
// whatever they take (#4516). Whichever zone it comes from, the pump below
// still runs. See ADR 0015's 2026-10-13 and 2026-10-29 amendments.
//
// # The pump is unconditional on X, not on the search succeeding
//
// "If X is 10 or more, creatures you control get +X/+X and gain haste
// until end of turn" is not gated on the search finding a card — it
// reads X off the announcement (CR 601.2b) and fires regardless, the
// same ruling Craterhoof Behemoth's own X-count establishes for a
// sibling clause. SearchLibrary's `Then` runs once the search has
// finished either way, so the X>=10 check sits there rather than
// inside anything that depends on `found`.
//
// # The pump itself
//
// BoostUntilEOT + GrantKeywordUntilEOT, over "creatures you control"
// snapshotted at THIS moment (CR 611.2c) — Craterhoof's own two-layer
// split (P/T in layer 7c, the keyword grant in layer 6) applies here
// unchanged, and is why one registry entry still calls two primitives
// rather than one.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "69872a9a-fe54-4e58-940c-89395af71acd",
		Name:         "Finale of Devastation",
		XMatters:     true,
		Completeness: effects.CompletenessFull,
		// #8076: its find grows with X. Not SearchesLibrary: it may
		// search only the graveyard.
		Purpose: game.Purpose{SearchesForX: true},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			x := ctx.X()
			tail := ctx.ItemTail(finaleOfDevastationPump)
			tail.N = x
			return effects.SearchLibrary{
				Player:    ctx.Controller(),
				Predicate: func(c game.Card) bool { return c.IsCreature() && c.ManaValue() <= x },
				Dest:      game.ZoneBattlefield,
				Limit:     1,
				Shuffle:   true,
				// #3217: "library and/or graveyard".
				AlsoGraveyard: true,
				Reason:        "Finale of Devastation — a creature card with mana value X or less",
				// #4253 slice 4: X and the item ride the tail.
				ThenTail: tail,
			}.Apply(ctx)
		},
	})
}

// finaleOfDevastationPump is "if X is 10 or more, creatures you control get
// +X/+X and gain haste until end of turn" (X is Tail.N). An on-disk key.
var finaleOfDevastationPump = effects.CardTail("finale-of-devastation/pump", func(ctx *effects.Context, o game.TailOutcome) error {
	x := o.Tail.N
	if x < 10 {
		return nil
	}
	yours := effects.And(effects.Creature(), effects.YouControl())
	if err := (effects.BoostUntilEOT{
		Match:     yours,
		Power:     x,
		Toughness: x,
		Label:     "Finale of Devastation — +X/+X",
	}).Apply(ctx); err != nil {
		return err
	}
	return effects.GrantKeywordUntilEOT{
		Match:    yours,
		Keywords: []string{"haste"},
		Label:    "Finale of Devastation — haste",
	}.Apply(ctx)
})
