package heuristic

import (
	"slices"
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_back_equips.go is Config.CrackBackEquips (#9811, the #8362 look-ahead
// series, look18): the crack-back counts the Equipment an opponent leaves
// lying on the battlefield, because it equips it on its next turn.
//
// The crack-back (race.go's raceCrack, crack_back.go) read each opposing
// creature at its power now. A creature already wearing an Equipment has
// the grant in that power. One the seat could equip next turn did not
// count: an Equipment its host left behind (the host died, blocked, or
// went to the command zone) or one cast and not yet equipped. In look18's
// arena audit (develop b0e0ebc8f, seed 1018206, turn 11) wubrg-dragons on
// 5 life committed a two-turn race on "crack-back 4 < my 5": boros-voltron
// had Aurelia, the Law Above (4 power, unblockable under Whispersilk Cloak)
// and an unattached Loxodon Warhammer (+3/+0, equip {3}) beside six
// lands. Its next turn equipped the Warhammer and swung for 7.
//
// With the switch, each opposing seat's Equipment that is not on one of
// the creatures the crack-back already counts, whose static rows give power
// (readAttachGrant), and whose equip row costs mana only, is equipped onto
// that seat's best attacker while the seat's mana pays for it, the largest
// grant first. The mana is the same as crack_back_growth.go's: the seat's
// noncreature permanents, each once, untapped only on its own turn. The
// best attacker is the hardest to block (can't be blocked, flying, menace,
// trample), then the biggest; the grant's keywords and "can't be blocked"
// go with it. It reads only the battlefield, which every seat sees.
//
// It errs toward a bigger crack-back, the race's usual direction: the
// mana is not shared with the activated growth rows, and the seat is
// taken to spend it on its Equipment. Left out: an equip row with X, a
// tap or any cost but mana, a row the engine says it can't activate, and
// an Equipment whose grant lowers toughness (Skullclamp).

// equippedGrown is theirs with seat's loose Equipment on it, as the seat
// can equip it on its next turn; theirs itself when nothing changes. A
// permanent in gone is not there. Copies: the view is not touched.
func (st *state) equippedGrown(seat string, theirs []*protocol.CardView, gone ...map[string]bool) []*protocol.CardView {
	if !st.crackEquips || len(theirs) == 0 {
		return theirs
	}
	isGone := func(id string) bool {
		return slices.ContainsFunc(gone, func(m map[string]bool) bool { return m[id] })
	}
	counted := make(map[string]bool, len(theirs))
	for _, c := range theirs {
		counted[c.InstanceID] = true
	}
	type loose struct {
		grant attachGrant
		cost  int
	}
	var gear []loose
	for i := range st.view.Battlefield.Cards {
		e := &st.view.Battlefield.Cards[i]
		if e.Controller != seat || !isEquipment(e) || isGone(e.InstanceID) {
			continue
		}
		if e.AttachedTo != nil && e.AttachedTo.Kind != "player" && counted[e.AttachedTo.ID] && !isGone(e.AttachedTo.ID) {
			continue // already in its host's power
		}
		g, ok := readAttachGrant(e)
		if !ok || g.pump.Power <= 0 {
			continue
		}
		row := equipRowOf(e)
		if row == nil || row.CantActivate != "" || !equipRowCostsOnlyMana(row) || row.TapCost {
			continue
		}
		cost := row.ManaCost
		if row.ChargedManaCost != nil {
			cost = *row.ChargedManaCost
		}
		if containsX(cost) {
			continue
		}
		gear = append(gear, loose{grant: g, cost: chargedEquipCost(row)})
	}
	if len(gear) == 0 {
		return theirs
	}
	sort.SliceStable(gear, func(i, j int) bool { return gear[i].grant.pump.Power > gear[j].grant.pump.Power })

	mana := st.crackSeatMana(seat, isGone)
	out := slices.Clone(theirs)
	changed := false
	for _, l := range gear {
		if l.cost > mana {
			continue
		}
		h := bestEquipHost(out)
		if h < 0 {
			break
		}
		mana -= l.cost
		cp := *out[h]
		cp.Power += l.grant.pump.Power
		cp.Toughness += l.grant.pump.Toughness
		cp.Abilities = append(slices.Clone(cp.Abilities), l.grant.pump.Keywords...)
		if l.grant.pump.CantBeBlocked && !slices.Contains(cp.Restrictions, "cant_be_blocked") {
			cp.Restrictions = append(slices.Clone(cp.Restrictions), "cant_be_blocked")
		}
		out[h] = &cp
		changed = true
	}
	if !changed {
		return theirs
	}
	return out
}

// containsX reports whether a mana cost has an X in it.
func containsX(cost string) bool {
	return slices.Contains([]byte(cost), 'X')
}

// crackSeatMana is the mana seat makes on its next turn for the
// crack-back's activations: its noncreature permanents, each once (every
// creature is attacking), untapped only when it is seat's turn now. A
// Treasure counts one. As growthTimes reads it (crack_back_growth.go).
func (st *state) crackSeatMana(seat string, isGone func(string) bool) int {
	theirTurn := st.isActive(seat)
	mana := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat || isCreature(c) || (theirTurn && c.Tapped) || isGone(c.InstanceID) {
			continue
		}
		n := repeatableMana(c)
		if n == 0 && slices.ContainsFunc(c.ManaAbilities, func(m protocol.ManaAbilityView) bool { return !m.AddsNoMana }) {
			n = 1
		}
		mana += n
	}
	return mana
}

// bestEquipHost is the index in theirs of the attacker an Equipment goes
// on: the hardest to block, then the biggest. -1 for none with power.
func bestEquipHost(theirs []*protocol.CardView) int {
	rank := func(c *protocol.CardView) int {
		switch {
		case hasRestriction(c, "cant_be_blocked"):
			return 4
		case hasKeyword(c, "flying"):
			return 3
		case hasKeyword(c, "menace"):
			return 2
		case hasKeyword(c, "trample"):
			return 1
		}
		return 0
	}
	best := -1
	for i, c := range theirs {
		if c.Power <= 0 && best >= 0 {
			continue
		}
		if best < 0 || rank(c) > rank(theirs[best]) || (rank(c) == rank(theirs[best]) && c.Power > theirs[best].Power) {
			best = i
		}
	}
	return best
}
