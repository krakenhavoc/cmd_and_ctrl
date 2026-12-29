package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// mulligan.go is #2693: an opening hand at the land floor is kept only
// if it can cast something soon. Review game 2 (06e98afa) kept Mountain,
// Exotic Orchard and five spells of three to seven mana on "2 lands in
// 7", and missed its third and fourth land drops with nothing to do.

// castableSoon reports whether the hand holds a nonland spell whose mana
// value is at most lands + KeepCastReach and whose coloured pips the
// hand's lands can make.
//
// Colours are read off each land's mana abilities (producedColors). A
// land whose abilities name no colour it can be read for, and is not a
// colourless-only land, counts as any colour: a fetch land (no mana
// ability on the view), Exotic Orchard ("any color an opponent's land
// could produce"). That errs toward keeping, which is the old
// behaviour. The reach is generic mana only: the land the hand is
// waiting to draw has no known colour.
//
// A card with no mana cost cannot be cast for one and does not count;
// an X spell counts at X = 0, as manaShort reads it.
func (p *Policy) castableSoon(hand []protocol.CardView, lands int) bool {
	return castableByLandsRead(hand, lands+p.cfg.KeepCastReach, p.cfg.KeepCountsManaLands, p.cfg.KeepCountsFilterLands, p.cfg.KeepReadsSplitHalves, p.cfg.KeepReadsFetchTypes)
}

// keepFloodTurn is the turn by which a hand at the land ceiling must
// cast something to be kept on the free mulligan (KeepFloodNeedsCast).
const keepFloodTurn = 4

// castableByTurn is castableSoon's test for a hand at the land ceiling
// (#7480): whether its lands, one played a turn, cast a nonland spell in
// it by `turn`. Seed 7562003 (mono-green-stompy) kept five Forests, Old
// Gnawbone {5}{G}{G} and Acidic Slime {3}{G}{G} on the free mulligan and
// cast nothing on its first three turns.
//
// Only the hand counts: that deck's commander, Goreclaw, costs four, and
// one cast on turn four does not make the hand a keep.
func (p *Policy) castableByTurn(hand []protocol.CardView, lands, turn int) bool {
	return castableByLandsRead(hand, min(lands, turn), p.cfg.KeepCountsManaLands, p.cfg.KeepCountsFilterLands, p.cfg.KeepReadsSplitHalves, p.cfg.KeepReadsFetchTypes)
}

// castableAtAll reports whether the hand's lands can pay the coloured
// pips of any nonland spell in it, at any mana value: whether the hand
// casts anything once its land drops come, whatever their colour.
//
// #6653 (KeepNeedsColour): two Plains and a hand of black spells
// casts nothing until it draws a black source, and the lands it draws
// are no more likely to be black than the deck's share.
func (p *Policy) castableAtAll(hand []protocol.CardView) bool {
	return castableByLandsRead(hand, -1, p.cfg.KeepCountsManaLands, p.cfg.KeepCountsFilterLands, p.cfg.KeepReadsSplitHalves, p.cfg.KeepReadsFetchTypes)
}

// castableBy is castableSoon's test with the mana-value cap explicit:
// a spell counts when its mana value is at most maxMV (any, when maxMV
// is negative) and the hand's lands cover its coloured pips. With
// manaOnly, a land that makes no mana by itself (makesManaAlone, #6702)
// pays nothing.
func castableBy(hand []protocol.CardView, maxMV int, manaOnly bool) bool {
	return castableByLands(hand, maxMV, manaOnly, false, false)
}

// castableByLands is castableBy with filters: under manaOnly, a filter
// land the hand can pay counts too (filter_lands.go, data35). With
// halves, a split card is cast as one of its halves (mulligan_split.go).
func castableByLands(hand []protocol.CardView, maxMV int, manaOnly, filters, halves bool) bool {
	return castableByLandsRead(hand, maxMV, manaOnly, filters, halves, false)
}

// castableByLandsRead is castableByLands with fetches: a fetch that names
// its land types counts as their colours only (mulligan_fetch_types.go).
func castableByLandsRead(hand []protocol.CardView, maxMV int, manaOnly, filters, halves, fetches bool) bool {
	have := map[string]int{}
	wild := 0
	for i := range hand {
		c := &hand[i]
		if !isLand(c) || (manaOnly && !handLandMakesMana(hand, c, filters)) {
			continue
		}
		colors, anyColour := handLandColours(c, fetches)
		if anyColour {
			wild++
		}
		for k := range colors {
			have[k]++
		}
	}
	for i := range hand {
		c := &hand[i]
		if isLand(c) || c.ManaCost == "" {
			continue
		}
		for _, cost := range handCastCosts(c, halves) {
			if costCastable(cost, maxMV, have, wild) {
				return true
			}
		}
	}
	return false
}

// costCastable reports whether a spell costing cost is within maxMV (any,
// when negative) and its coloured pips are covered by have and wild.
func costCastable(cost string, maxMV int, have map[string]int, wild int) bool {
	if maxMV >= 0 && manaValue(cost, 0) > maxMV {
		return false
	}
	gap := 0
	for k, n := range colorPips(cost) {
		if d := n - have[k]; d > 0 {
			gap += d
		}
	}
	return gap <= wild
}

// colorlessOnly reports whether every repeatable mana ability a land has
// makes only {C}, like Field of the Dead's. Such a
// land pays generic costs and no coloured pip.
func colorlessOnly(c *protocol.CardView) bool {
	seen := false
	for i := range c.ManaAbilities {
		ab := &c.ManaAbilities[i]
		if !ab.TapCost || ab.SacrificeCost || ab.ExileSelf || ab.AddsNoMana {
			continue
		}
		if ab.Produced == "" {
			return false
		}
		for _, r := range ab.Produced {
			switch r {
			case 'W', 'U', 'B', 'R', 'G':
				return false
			}
		}
		seen = true
	}
	return seen
}

// hasSpell reports whether the hand holds a nonland card with a mana
// cost: one castableAtAll can judge.
func hasSpell(hand []protocol.CardView) bool {
	for i := range hand {
		if !isLand(&hand[i]) && hand[i].ManaCost != "" {
			return true
		}
	}
	return false
}

// makesManaAlone reports whether a land in an opening hand makes mana by
// itself (#6702): it has a {T} mana ability with no mana in its cost and
// no sacrifice, or no mana ability on the view at all, as a fetch land
// has. Cabal Coffers ("{2}, {T}: Add {B} for each Swamp you control")
// and a filter land ("{1}, {T}: Add {U}{B}") make nothing until another
// source pays them, so the hand cannot count them as a land drop's mana.
//
// A land that enters tapped still counts: by the turn the hand wants
// its second land's mana, Myriad Landscape's {C} or Evolving Wilds'
// basic is there. A colourless one counts as the colourless mana it
// makes; colorlessOnly keeps it off coloured pips.
func makesManaAlone(c *protocol.CardView) bool {
	if len(c.ManaAbilities) == 0 {
		return true
	}
	for i := range c.ManaAbilities {
		ab := &c.ManaAbilities[i]
		if !ab.TapCost || ab.SacrificeCost || ab.ExileSelf || ab.AddsNoMana || ab.UntapCost {
			continue
		}
		if ab.ManaCost == "" {
			return true
		}
	}
	return false
}

// handLands counts the hand's lands two ways: every land (what a keep
// can bottom, and what makes a hand all lands) and the ones that make
// mana by themselves (what the hand can cast with). Without
// KeepCountsManaLands both are every land.
func (p *Policy) handLands(hand []protocol.CardView) (all, mana int) {
	for i := range hand {
		c := &hand[i]
		if !isLand(c) {
			continue
		}
		all++
		if !p.cfg.KeepCountsManaLands || handLandMakesMana(hand, c, p.cfg.KeepCountsFilterLands) {
			mana++
		}
	}
	return all, mana
}

// hasRamp reports whether the hand holds a mana source its own lands can
// cast: a nonland card with a repeatable mana ability (a rock or a dork)
// or a spell that puts lands onto the battlefield (Rampant Growth,
// Cultivate), whose mana value is at most lands and whose coloured
// pips those lands cover.
func hasRamp(hand []protocol.CardView, lands int) bool {
	var ramp []protocol.CardView
	for i := range hand {
		c := &hand[i]
		if isLand(c) {
			ramp = append(ramp, *c)
			continue
		}
		if c.ManaCost == "" || manaValue(c.ManaCost, 0) > lands {
			continue
		}
		if repeatableManaSource(c) || (c.Purpose != nil && c.Purpose.Lands > 0) {
			ramp = append(ramp, *c)
		}
	}
	return len(ramp) > 0 && hasSpell(ramp) && castableBy(ramp, lands, true)
}

// repeatableManaSource reports whether a nonland card has a {T} mana
// ability with no sacrifice: a mana rock or a mana creature.
func repeatableManaSource(c *protocol.CardView) bool {
	for i := range c.ManaAbilities {
		ab := &c.ManaAbilities[i]
		if ab.TapCost && !ab.SacrificeCost && !ab.ExileSelf && !ab.AddsNoMana && ab.ManaCost == "" {
			return true
		}
	}
	return false
}
