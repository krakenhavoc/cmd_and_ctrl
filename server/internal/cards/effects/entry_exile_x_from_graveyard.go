package effects

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// entry_exile_x_from_graveyard.go — "As this creature enters, exile X
// <cards> from your graveyard. If you can't, put this creature into its
// owner's graveyard instead of onto the battlefield. For each card exiled
// this way, this creature enters with a <one of these> counter on it."
// (Frankenstein's Monster, ADR 0170 amendment 2026-12-01.)
//
// One CR 614.1c replacement with the choice inside it: the
// EntryCardChoice of ADR 0098 with the graveyard-exile action
// (game.EntryCardExileFromGraveyard). X is the spell's (CR 107.3m), the
// count is fixed (Min == Max == X, CountIsX), and with fewer than X cards
// the clause admits the offer applies Replace without asking: the entry
// becomes a move to the owner's graveyard, as Lotus Vale's does
// (entersOnlyIf). An entry that was not a resolving spell has X = 0 (CR
// 107.3g): nothing is exiled and it enters with no counters. After the
// exile, CounterPerCard asks one entry_counter_kind question per card
// that really reached exile, and the creature enters with those counters
// (CR 122.1a).

// AsEntersExileXFromYourGraveyard is that replacement row. `clause` is the
// card's words ("creature cards"), `matches` the same clause over a card
// in the graveyard, and `counters` the counter kinds a card may buy, in
// the card's order (each a P/T counter, "+2/+0").
//
// It panics at init on a counter name that is not a P/T counter, which
// the engine's prompt would refuse as an answer.
func AsEntersExileXFromYourGraveyard(name, clause string, matches func(game.Card) bool, counters ...string) game.ReplacementEffect {
	for _, k := range counters {
		if _, _, ok := game.ParsePTCounter(k); !ok {
			panic(fmt.Sprintf("effects: %s: %q is not a power/toughness counter", name, k))
		}
	}
	r := entersOnlyIf(name,
		fmt.Sprintf("%s — exile X %s from your graveyard so it enters.", name, clause),
		&game.EntryCardChoice{
			Action:         game.EntryCardExileFromGraveyard,
			Matches:        matches,
			CountIsX:       true,
			CounterPerCard: counters,
		})
	r.RowLabel = fmt.Sprintf("As it enters, exile X %s from your graveyard, or it goes to the graveyard instead.", clause)
	return r
}
