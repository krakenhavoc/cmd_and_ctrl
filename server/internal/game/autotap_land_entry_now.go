package game

import (
	"strings"

	"github.com/google/uuid"
)

// autotap_land_entry_now.go — tap56. The held-cards judge counts a land
// in hand as mana this turn while a land drop is left (#6777, #7767). A
// land whose own entry is conditional was counted whatever the board
// said, so a checkland with neither of its types, a fastland beside three
// other lands, a slowland or battle land short of its count, a bond land
// with one opponent left and a reveal land with nothing to reveal all
// stood in for the colour a held card needs, and the payment spent that
// colour. Each reads here the board its purpose names, as the bot's
// ownLandEntry does on the wire.

// landEntersTappedNowLocked reports whether land `c`, played from hand by
// `controller` now, enters tapped by its own replacement. An
// unconditional tapland is "tapped" in its purpose. A conditional one is
// read against the controller's board and hand. A shockland's life is
// the player's to pay, so it counts as untapped, and an entry this can't
// read counts as untapped, as before. An entry with no projected field
// asks its own condition (ownEntryConditionFailsLocked).
func landEntersTappedNowLocked(g *Game, c *Card, controller uuid.UUID) bool {
	p := CardPurposeOfPtr(c)
	if p.LandEntry != "" {
		return p.LandEntry == "tapped"
	}
	switch {
	case p.LandEntryUnlessLandTypes != "":
		return !g.controlsLandOfTypeLocked(controller, c.InstanceID, strings.Fields(p.LandEntryUnlessLandTypes))
	case p.LandEntryOtherLandsAtLeast > 0:
		return g.landsControlledLocked(controller, c.InstanceID, false) < p.LandEntryOtherLandsAtLeast
	case p.LandEntryOtherLandsAtMost > 0:
		return g.landsControlledLocked(controller, c.InstanceID, false) > p.LandEntryOtherLandsAtMost
	case p.LandEntryBasicsAtLeast > 0:
		return g.landsControlledLocked(controller, c.InstanceID, true) < p.LandEntryBasicsAtLeast
	case p.LandEntryOpponentsAtLeast > 0:
		return g.liveOpponentsOfLocked(controller) < p.LandEntryOpponentsAtLeast
	case p.LandEntryRevealsLandTypes != "":
		return !g.handHoldsLandOfTypeLocked(controller, c.InstanceID, strings.Fields(p.LandEntryRevealsLandTypes))
	}
	return ownEntryConditionFailsLocked(g, c, controller)
}

// ownEntryConditionFailsLocked is landEntersTappedNowLocked for an entry
// no purpose field projects (#8422): a land whose only own replacement is
// effects.SelfEntersTappedUnless's row (a Reality Fracture Annex's "unless
// you control a planeswalker", a Turbulent land's, Temple of Khonshu's).
// The row's AppliesTo is asked with the entry event playing the land
// would make; true is the condition failing, so the land enters tapped.
func ownEntryConditionFailsLocked(g *Game, c *Card, controller uuid.UUID) bool {
	d := catalogDef(catalogKeyOf(c))
	if d == nil || len(d.Replacements) != 1 {
		return false
	}
	r := &d.Replacements[0]
	if !r.SelfEntersTappedUnlessCondition || r.ActiveWhen != (Designation{}) || r.AppliesTo == nil {
		return false
	}
	src := *c
	src.Controller = controller
	ev := &ReplacementEvent{Kind: RepEventMove, OldZone: ZoneHand, NewZone: ZoneBattlefield, CardID: c.InstanceID, Actor: controller}
	return r.AppliesTo(ev, g, &src)
}

// controlsLandOfTypeLocked reports whether `controller` controls a land
// other than `except` with one of `types` (a checkland's condition: a
// shockland or another checkland's type counts).
func (g *Game) controlsLandOfTypeLocked(controller, except uuid.UUID, types []string) bool {
	if g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != controller || c.InstanceID == except || !c.IsLand() {
			continue
		}
		for _, t := range types {
			if c.HasSubtype(t) {
				return true
			}
		}
	}
	return false
}

// landsControlledLocked counts the lands `controller` controls other than
// `except`, only the basic ones when `basic` is set.
func (g *Game) landsControlledLocked(controller, except uuid.UUID, basic bool) int {
	if g.Battlefield == nil {
		return 0
	}
	n := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != controller || c.InstanceID == except || !c.IsLand() {
			continue
		}
		if basic && !c.HasSupertype("Basic") {
			continue
		}
		n++
	}
	return n
}

// liveOpponentsOfLocked counts `controller`'s opponents still in the game
// (CR 800.4a: a player who left is no one's opponent).
func (g *Game) liveOpponentsOfLocked(controller uuid.UUID) int {
	n := 0
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated && g.IsOpponent(controller, p.ID) {
			n++
		}
	}
	return n
}

// handHoldsLandOfTypeLocked reports whether `controller`'s hand holds a
// land card other than `except` with one of `types`: a reveal land's
// card to reveal.
func (g *Game) handHoldsLandOfTypeLocked(controller, except uuid.UUID, types []string) bool {
	p := g.playerByIDLocked(controller)
	if p == nil || p.Hand == nil {
		return false
	}
	for i := range p.Hand.Cards {
		c := &p.Hand.Cards[i]
		if c.InstanceID == except || !c.IsLand() {
			continue
		}
		for _, t := range types {
			if c.HasSubtype(t) {
				return true
			}
		}
	}
	return false
}
