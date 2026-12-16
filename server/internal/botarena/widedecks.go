package botarena

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// widedecks.go is the wide tables (#3615): eight Commander decks in
// archetypes the nightly's twelve curated decks do not have, so that a
// heuristic change tuned on those twelve shows whether it carries over.
//
// The curated tables (DefaultStrengthTables) stay exactly as they are,
// so a number measured on them before this file still compares.
// `boteval strength --tables wide` runs these two tables instead, and
// `--tables all` runs all five.
//
// # Why they are not in the deck catalog
//
// They are evaluation decks, not a shop window: internal/decks is what
// the pickers offer, and holds its decks to a hand-built bar (a named
// mechanic, a Purpose on every spell, reviewed exclusions) that these
// do not try to meet. They were dealt from a Scryfall dump, the
// work/s82-cards branch's, by a script: the commander and a theme quota
// first (tokens, counterspells, reanimation, Vampires, landfall,
// planeswalkers, group hug, Ninjas), then ramp, removal, wipes and
// draw, then the best-ranked fillers, each from cards the engine's
// catalog grades full, legal in Commander, not a game changer, and
// ranked on EDHREC, so the lists look like what players bring. Fast
// mana, tutors, combo pieces, extra turns, land destruction, stax
// pieces and cards that name a creature type were left out, and so was
// Scute Swarm: at six lands every landfall doubles its copies, and in
// the first 256-game run it reached 317 copies and 194 triggers on the
// stack by turn 9 and stalled four games at the ten-minute wall clock.
//
// widedecks_test.go holds them to the catalog's own per-deck rules:
// a hundred cards, singleton, colour identity, and every non-basic card
// registered.
//
// Their ids are the decks' wire ids for the arena (`--decks`) and
// strength; decks.Lookup does not see them.

// WideStrengthTables are the wide tables: four decks each, every one an
// archetype the curated tables lack.
var WideStrengthTables = [][]string{
	{"selesnya-tokens", "azorius-counters", "golgari-reanimator", "mardu-vampires"},
	{"jund-landfall", "atraxa-superfriends", "group-hug", "dimir-ninjas"},
}

// wideDecks is the wide tables' registry, in table order.
var wideDecks = []decks.Deck{
	selesnyaTokens,
	azoriusCounters,
	golgariReanimator,
	marduVampires,
	jundLandfall,
	atraxaSuperfriends,
	groupHug,
	dimirNinjas,
}

// WideDecks returns the wide tables' decks, in table order. The Deck
// values share their Mainboard arrays with the registry: read-only.
func WideDecks() []decks.Deck {
	return append([]decks.Deck(nil), wideDecks...)
}

// wideDeck is the wide deck with this id, if there is one.
func wideDeck(id string) (decks.Deck, bool) {
	for _, d := range wideDecks {
		if d.ID == id {
			return d, true
		}
	}
	return decks.Deck{}, false
}

// loadWideDeck deals a wide deck through the catalog's own pipeline
// (decks.Deck.Load: parse, resolve against the dump, the oracle-ID
// check, Validate), as CuratedDeck does a curated one.
func loadWideDeck(idx *cards.Index, d decks.Deck) ([]game.Card, error) {
	if idx == nil {
		return nil, fmt.Errorf("botarena: deck %q needs a Scryfall dump (--dump or $CMDCTRL_SCRYFALL_DUMP)", d.ID)
	}
	list, err := d.Load(idx)
	if err != nil {
		return nil, fmt.Errorf("botarena: %w", err)
	}
	return list.ToGameCards(), nil
}
