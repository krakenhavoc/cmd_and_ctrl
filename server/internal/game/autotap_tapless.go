package game

import (
	"math/bits"
	"strings"

	"github.com/google/uuid"
)

// autotap_tapless.go — tap17 (#7326): a permanent with a mana ability
// that needs no {T} beside one that does.
//
// The Ramos artifacts (Heart, Skull, Eye, Horn and Tooth of Ramos) have
// "{T}: Add <c>" and "Sacrifice this: Add <c>". The planner books one
// candidate per permanent (tapPlan.hasCard, ADR 0093 Decision 6), so one
// payment reaches one of the two rows (or both, as a last resort, since the
// 2026-12-23 amendment: autotap_paired.go). A payment that pays with a land
// and leaves the Ramos artifact untapped then has to give the artifact up
// for its second mana, where one that taps the artifact and leaves the land
// has the land's mana first: after the tap, the sacrifice row is still a
// candidate (manaSourceTappedOut asks only of {T} rows).
//
// So between sources equal on every other key, both recruit orders take
// the {T} row of such a permanent first (tapSource.KeepsTapless), and
// manaLeftAfter counts the tapless row of a permanent a plan only taps.
// A tapless sacrifice row is still a last resort: no payment sacrifices
// a Ramos artifact where its tap pays.
//
// ORDERING ONLY (#1212): the same cost from the same candidates. Manual
// activation of either row is untouched.

// stampKeepsTapless marks each {T} candidate whose permanent has another
// candidate among `sources` that needs no {T}.
func stampKeepsTapless(sources []tapSource) {
	var tapless map[uuid.UUID]bool
	for i := range sources {
		if !sources[i].Taps && !sources[i].LeavesHand {
			if tapless == nil {
				tapless = map[uuid.UUID]bool{}
			}
			tapless[sources[i].CardID] = true
		}
	}
	if tapless == nil {
		return
	}
	for i := range sources {
		if sources[i].Taps && tapless[sources[i].CardID] {
			sources[i].KeepsTapless = true
		}
	}
}

// tapOnlyPlanned is the permanents `plan` books only through {T} rows
// of `sources`: their tapless rows are still sources after the payment.
func tapOnlyPlanned(plan tapPlan, sources []tapSource) map[uuid.UUID]bool {
	var out map[uuid.UUID]bool
	spent := map[uuid.UUID]bool{}
	for _, e := range plan {
		s, ok := sourceFor(sources, e)
		if !ok || !s.Taps || !s.KeepsTapless {
			spent[e.CardID] = true
			continue
		}
		if out == nil {
			out = map[uuid.UUID]bool{}
		}
		out[e.CardID] = true
	}
	for id := range spent {
		delete(out, id)
	}
	return out
}

// stampPermanentColors sets each candidate's PermanentColors (tap67,
// #8575): the colours (W, U, B, R, G) its permanent's candidates make
// between them, as permanentGenericTiers reads them, so a row of a
// permanent with a wider row ranks after a source that makes only what
// it pays. No map: a board has tens of candidates, and only a permanent
// with two of them needs the second loop.
func stampPermanentColors(sources []tapSource) {
	var buf [32]uint8
	masks := buf[:0]
	for i := range sources {
		var m uint8
		for _, slot := range sources[i].Slots {
			for _, opt := range slot.Options {
				if k := strings.Index("WUBRG", opt); k >= 0 && len(opt) == 1 {
					m |= 1 << k
				}
			}
		}
		masks = append(masks, m)
	}
	for i := range sources {
		m := masks[i]
		for j := range sources {
			if j != i && sources[j].CardID == sources[i].CardID {
				m |= masks[j]
			}
		}
		sources[i].PermanentColors = int8(bits.OnesCount8(m))
	}
}
