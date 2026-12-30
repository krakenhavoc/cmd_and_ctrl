package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fetch_untap_later.go is #8492's Config.FetchUntapLaterWaits: of two
// fetch lands whose land enters tapped now, the one whose land untaps
// later goes second.
//
// Fabled Passage and Evolving Wilds both put a basic onto the battlefield
// tapped, and on an early turn with no use for the turn's mana both are
// priced "land drop: this turn's mana goes unused, the tapped land now",
// so the tie went to whichever came first. But the Passage's basic
// untaps once its controller controls four lands (its row declares
// LandsUntappedAtLands 4, #8482), and the Wilds' never does. The Wilds
// now and the Passage later is never worse, and it is a mana better on
// the turn the Passage is played beside three other lands. bot180's
// audit (seed 1800000, round 1, seat 1) played the Passage first on
// turn 1.
//
// With the switch on, such a drop is priced fetchUntapLaterShare below
// the tie when another land on offer is an idle fetch whose land never
// untaps. Beside enough lands that its land untaps now, the Passage is
// not an idle tapland drop at all and is not held back.

// fetchUntapLaterShare is how far below the tie the later-untapping
// fetch goes: less than any other land-order step, so it only breaks
// the tie.
const fetchUntapLaterShare = 0.05

// fetchUntapLaterCost is fetchUntapLaterShare when m plays a fetch whose
// land would stay tapped now but untaps at a land count the bot has not
// reached, and another idle land drop on offer is a fetch whose land
// never untaps.
func (p *Policy) fetchUntapLaterCost(st *state, m legal.Move, c *protocol.CardView) float64 {
	if !p.cfg.FetchUntapLaterWaits {
		return 0
	}
	at, lands := fetchUntapAt(c)
	if at <= 0 {
		return 0
	}
	mine := 0
	for _, b := range st.bfCards() {
		if b.Controller == st.me && isLand(b) {
			mine++
		}
	}
	if mine+lands >= at {
		// Its land untaps now: the Passage beside three other lands.
		return 0
	}
	for _, other := range st.landChoices {
		if other.Kind != legal.KindLand || other.Source == m.Source {
			continue
		}
		alt := st.castSource(decode[castParams](other.Params).InstanceID)
		if alt == nil {
			continue
		}
		if altAt, altLands := fetchUntapAt(alt); altLands > 0 && altAt == 0 && !fetchUntapsNow(alt) && p.idleTapland(st, other, alt) {
			return fetchUntapLaterShare
		}
	}
	return 0
}

// fetchUntapAt reads c's fetch row: the land count at which the lands it
// puts down untap (0 when they never do), and how many it puts down (0
// when c has no fetch row).
func fetchUntapAt(c *protocol.CardView) (at, lands int) {
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "activated" || r.Purpose == nil || r.Purpose.Lands <= 0 {
			continue
		}
		return r.Purpose.LandsUntappedAtLands, r.Purpose.Lands
	}
	return 0, 0
}

// fetchUntapsNow reports whether c's fetch row puts its lands down
// untapped (a Polluted Delta), which is not a tapped-land tie at all.
func fetchUntapsNow(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "activated" && r.Purpose != nil && r.Purpose.Lands > 0 && r.Purpose.LandsUntapped > 0 {
			return true
		}
	}
	return false
}
