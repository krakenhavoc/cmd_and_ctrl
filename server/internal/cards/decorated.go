package cards

import (
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// decorated.go is S82 gap9 Q26 (#6479): the parts of Topdeck the Halls'
// "decorated" ("premiums, promos, and cards with alternate frames or art")
// that need more than one printing to answer, derived by Load from every
// record in the dump, never read from one record. Owner answer Q26 (a):
//
//   - an alternate frame is a printing whose frame_effects include
//     showcase, extendedart or inverted, whose border_color is borderless,
//     whose full_art is true, or whose frame is older than its set's usual
//     frame (the frame most of the set's printings use);
//   - an alternate art is a printing whose illustration_id differs from
//     the card's first printing's (its earliest English paper release, the
//     lowest set code on a tie and then the lowest collector number, so a
//     set's showcase printing never counts as the first).
//
// Premium (the deck entry's foil mark, S8-39) and promo (Scryfall's promo
// flag) are read from the deck entry and the record; see Card.Decorated.

// alternateFrameEffects are the frame_effects that make an alternate frame.
var alternateFrameEffects = []string{"showcase", "extendedart", "inverted"}

// frameRank orders Scryfall's frame editions oldest first; 0 is a frame
// with no place in that order ("future", unknown), never older than another.
func frameRank(frame string) int {
	switch frame {
	case "1993":
		return 1
	case "1997":
		return 2
	case "2003":
		return 3
	case "2015":
		return 4
	}
	return 0
}

// printDecoration is what Load derives for the decorated pass: each set's
// usual frame and each oracle ID's first-printing illustration.
type printDecoration struct {
	usualFrame map[string]string
	firstArt   map[uuid.UUID]string
}

// firstPrint is the running pick of a card's first printing.
type firstPrint struct {
	released, set, number, art string
}

// before reports whether a printing released on date in set with number
// comes before f.
func (f firstPrint) before(date, set, number string) bool {
	if f.released == "" || date != f.released {
		return f.released == "" || date < f.released
	}
	if set != f.set {
		return set < f.set
	}
	return collectorLess(number, f.number)
}

// collectorLess orders collector numbers numerically where both are
// numbers ("9" before "10"), else as strings.
func collectorLess(a, b string) bool {
	na, ea := strconv.Atoi(a)
	nb, eb := strconv.Atoi(b)
	if ea == nil && eb == nil {
		return na < nb
	}
	return a < b
}

// printDecorations reads every set's usual frame (its most common frame; on
// a tie the newer one, so a printing is never called older on a coin flip)
// and every oracle ID's first-printing illustration.
func printDecorations(all map[uuid.UUID]Card) printDecoration {
	frames := map[string]map[string]int{}
	first := map[uuid.UUID]firstPrint{}
	for _, c := range all {
		if c.SetCode != "" && c.Frame != "" && c.Layout != "token" && c.Layout != "double_faced_token" {
			m := frames[c.SetCode]
			if m == nil {
				m = map[string]int{}
				frames[c.SetCode] = m
			}
			m[c.Frame]++
		}
		art := c.PrintedIllustrationID()
		if c.OracleID == uuid.Nil || art == "" || c.SetCode == "" || c.ReleasedAt == "" || c.Digital ||
			(c.Lang != "" && c.Lang != "en") || c.Layout == "token" || c.Layout == "double_faced_token" ||
			c.Layout == "art_series" || historyExcludedSetTypes[c.SetType] {
			continue
		}
		if f := first[c.OracleID]; f.before(c.ReleasedAt, c.SetCode, c.CollectorNo) {
			first[c.OracleID] = firstPrint{released: c.ReleasedAt, set: c.SetCode, number: c.CollectorNo, art: art}
		}
	}
	out := printDecoration{usualFrame: make(map[string]string, len(frames)), firstArt: make(map[uuid.UUID]string, len(first))}
	for set, m := range frames {
		best, n := "", -1
		for fr, k := range m {
			if k > n || (k == n && (frameRank(fr) > frameRank(best) || (frameRank(fr) == frameRank(best) && fr > best))) {
				best, n = fr, k
			}
		}
		out.usualFrame[set] = best
	}
	for id, f := range first {
		out.firstArt[id] = f.art
	}
	return out
}

// alternateFrame reports whether c's printing has an alternate frame,
// given its set's usual frame.
func alternateFrame(c Card, usual string) bool {
	for _, e := range c.FrameEffects {
		if slices.Contains(alternateFrameEffects, strings.ToLower(e)) {
			return true
		}
	}
	if c.BorderColor == "borderless" || c.FullArt {
		return true
	}
	r, u := frameRank(c.Frame), frameRank(usual)
	return r > 0 && u > 0 && r < u
}

// patchDecorations stamps each card in m with its alternate frame and
// alternate art.
func patchDecorations[K comparable](m map[K]Card, d printDecoration) {
	for k, c := range m {
		frame := alternateFrame(c, d.usualFrame[c.SetCode])
		art := false
		if own, firstArt := c.PrintedIllustrationID(), d.firstArt[c.OracleID]; own != "" && firstArt != "" {
			art = own != firstArt
		}
		if frame != c.AlternateFrame || art != c.AlternateArt {
			c.AlternateFrame, c.AlternateArt = frame, art
			m[k] = c
		}
	}
}

// Decorated reports whether this copy is "decorated" in Topdeck the Halls'
// sense (owner answer Q26 a): a premium (its deck entry's foil mark), a
// promo (Scryfall's promo flag), or a printing with an alternate frame or
// an alternate art (derived by Load). Read by the deck importer, which
// stamps it on game.PrintedFacts.Decorated.
func (c Card) Decorated() bool {
	return c.Foil || c.Promo || c.AlternateFrame || c.AlternateArt
}
