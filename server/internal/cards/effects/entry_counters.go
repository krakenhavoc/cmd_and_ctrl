package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// entry_counters.go — the catalog's declarations for "this permanent
// enters with N counters on it", where N is read from the spell that
// became it (CR 614.1c, #1002).
//
// Three families of "enters with counters" live in this catalog, and
// they are three different slots because they read three different
// things:
//
//	b10EntersWithCounters      a PRINTED number      Replacements
//	b19EntersWithCountersCounted  a count off the BOARD  Replacements
//	this file                  the ANNOUNCEMENT      EntersWithCountersFromCast
//
// The first two are ordinary CR 614 self-replacements: everything they
// need is reachable from (g, src) while the entry window is open. The
// third is not — "X" and "each colour of mana spent to cast it" are
// facts about the cast, and a replacement is handed the game, the
// source and the event, none of which carries the resolving stack
// item. That is why sunburst and thirteen X-creatures used to put
// their counters on in OnResolve instead, a beat before the permanent
// existed, and each declared a caveat saying so.
//
// The engine now seeds these clauses onto the entry event from the
// StackItem that is right there (game/entry_counters.go), so a card
// file declares the arithmetic and nothing else. The constructors
// below are the whole vocabulary; a card never builds a
// game.EntryCountersFromCast by hand, exactly as mana_spent.go's rule
// is that a card never reaches into game.PaidCost by hand.

// XCounters is CR 614.1c's commonest spelling: "this permanent enters
// with X <kind> counters on it", the announced X and nothing else.
//
// Cast for X=0 it puts no counters on, so a printed 0/0 enters as the
// 0/0 it is and CR 704.5f puts it into its owner's graveyard at the
// next state-based check (#691, game.Card.ToughnessIsKnown). That is
// the printed behaviour, and it is why the clause must NOT floor at
// one.
func XCounters(kind string) game.EntryCountersFromCast {
	return game.EntryCountersFromCast{
		CountIsX: true,
		Kind:     kind,
		Count:    func(cast game.CastCounts) int { return cast.X },
	}
}

// RollXDiceCounters is "As this permanent enters, roll X d<sides>. It
// enters with a number of <kind> counters on it equal to the total of
// those results" (Neverwinter Hydra, #5682). X is the spell's announced
// X (CR 107.3m), so the engine rolls as the spell resolves, before the
// entry begins, through the ordinary dice door: a replacement of the
// roll applies, an ignored roll counts for nothing (CR 706.6) and
// "whenever you roll one or more dice" sees the rest. Put onto the
// battlefield without being cast, or cast for X=0, it rolls nothing and
// gets no counters.
func RollXDiceCounters(kind string, sides int) game.EntryCountersFromCast {
	return game.EntryCountersFromCast{
		Kind:       kind,
		RollXSides: sides,
		Count:      func(cast game.CastCounts) int { return cast.EntryRoll },
	}
}

// CountersPerKick is "this permanent enters with `per` <kind> counters
// on it for each time it was kicked" (CR 702.33d) — Everflowing
// Chalice's charge counter per multikick. Kicker and multikicker
// count together, because no rules text tells them apart.
//
// A single kicker is the same clause paid at most once: Vodalian
// Serpent's "If this creature was kicked, it enters with four +1/+1
// counters on it" is CountersPerKick(game.CounterPlusOne, 4).
func CountersPerKick(kind string, per int) game.EntryCountersFromCast {
	return game.EntryCountersFromCast{
		Kind:    kind,
		PerKick: per,
		Count:   func(cast game.CastCounts) int { return cast.Kicked * per },
	}
}

// XCountersIfKicked is "If this creature was kicked, it enters with X
// <kind> counters on it", where X is the {X} of its kicker (Emblazoned
// Golem, #2575; CR 107.3m reads the spell's X for the entry). An
// unkicked cast announces no X and gets none.
func XCountersIfKicked(kind string) game.EntryCountersFromCast {
	return game.EntryCountersFromCast{
		Kind: kind,
		Count: func(cast game.CastCounts) int {
			if cast.Kicked <= 0 {
				return 0
			}
			return cast.X
		},
	}
}

// CountersIfKickedWith is "if this creature was kicked with its
// <cost> kicker, it enters with <n> <kind> counters on it" (CR
// 702.33f, #2360) — the Volvers. `cost` is spelled as the card's
// Kickers declaration spells it. A clause per kicker, so a Volver
// kicked with both gets both.
func CountersIfKickedWith(kind, cost string, n int) game.EntryCountersFromCast {
	return game.EntryCountersFromCast{
		Kind: kind,
		Count: func(cast game.CastCounts) int {
			if cast.KickedWith(cost) {
				return n
			}
			return 0
		},
	}
}

// CountersPerDelved is "this permanent enters with a <kind> counter on
// it for each <kind of> card exiled with it", where "exiled with it"
// is CR 607.2q's link to the cards delve exiled to pay for the spell
// (ADR 0100 sub-PR 2) — Murktide Regent's "a +1/+1 counter on it for
// each instant and sorcery card exiled with it".
//
// `match` is asked of each linked card as it sits in exile (its
// printed characteristics: a card off the battlefield has no layered
// ones), and nil counts every one. A card that left exile before the
// permanent entered is not asked at all: it is a new object (CR 400.7)
// and CastCounts.Delved no longer holds it.
func CountersPerDelved(kind string, match func(game.Card) bool) game.EntryCountersFromCast {
	return game.EntryCountersFromCast{
		Kind: kind,
		Count: func(cast game.CastCounts) int {
			n := 0
			for _, c := range cast.Delved {
				if match == nil || match(c) {
					n++
				}
			}
			return n
		},
	}
}
