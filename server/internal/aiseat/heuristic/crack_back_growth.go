package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_back_growth.go — #7546: the crack-back counts the team growth an
// opponent's own activated abilities pay for on its next turn
// (Config.CrackBackTeamGrowth).
//
// The crack-back (crack_back.go, race.go) read each opposing creature at
// its power now, plus the pumps that fire as it attacks (attackPumped).
// Olivia, Opulent Outlaw's "{3}, Sacrifice two Treasures: Put two +1/+1
// counters on each creature you control" took her seat's board from 16
// power to 36 in one turn of deal 7605006, and Purphoros, God of the
// Forge's "{2}{R}: Creatures you control get +1/+0" does the same with
// every spare land. The bot kept home the blockers a 16-power swing needs.
//
// With the switch, an opposing team swings as big as the best one of its
// controller's repeatable growth rows makes it: an activated row with a
// mana cost that declares TeamCounters or a TeamPump with power,
// activated as often as the seat can pay for (growthTimes). The mana is
// what its noncreature permanents make, each once: the crack-back has
// every creature attacking, so none of them taps for mana. On the seat's
// own turn only untapped sources count; on any other they untap first.
//
// The row's other costs hold the count down. A sacrifice clause is paid
// with the noncreature permanents its sacrifice_options list, and a
// Treasure sacrificed to the row makes no mana. A row that taps or
// sacrifices its source, or charges anything else that does not come
// back (life, cards, counters, energy), counts once. Left out: a row
// with X or no mana to pay, a per-creature pump, a row the engine says is
// spent or barred, and a creature with no power before the growth, which
// the crack-back never counted as an attacker.

// grownTeam is theirs, seat's attackers on its next turn, with what it
// animates only on its own turn (ownTurnAnimated, crack_own_turn.go,
// #10156), as its own beginning-of-combat counters (combatGrown, #7692),
// its loose Equipment (equippedGrown, crack_back_equips.go) and then its
// best activated growth row (activatedGrown) leave them.
func (st *state) grownTeam(seat string, theirs []*protocol.CardView, gone ...map[string]bool) []*protocol.CardView {
	theirs = st.ownTurnAnimated(seat, theirs, gone...)
	return st.activatedGrown(seat, st.equippedGrown(seat, st.combatGrown(seat, theirs, gone...), gone...), gone...)
}

// activatedGrown is theirs, seat's attackers on its next turn, as its best
// activated growth row leaves them; theirs itself when no row reaches
// them. A row on a permanent in gone is not there to activate. Copies:
// the view is not touched.
func (st *state) activatedGrown(seat string, theirs []*protocol.CardView, gone ...map[string]bool) []*protocol.CardView {
	if !st.crackGrowth || len(theirs) == 0 {
		return theirs
	}
	var best *protocol.PurposeView
	bestTimes, bestAdded := 0, 0
	for i := range st.view.Battlefield.Cards {
		src := &st.view.Battlefield.Cards[i]
		if src.Controller != seat || slices.ContainsFunc(gone, func(m map[string]bool) bool { return m[src.InstanceID] }) {
			continue
		}
		for j := range src.ActivatedAbilities {
			ab := &src.ActivatedAbilities[j]
			reached := 0
			for _, c := range theirs {
				if growthPower(ab.Purpose, c) > 0 {
					reached++
				}
			}
			if reached == 0 {
				continue
			}
			times := st.growthTimes(seat, src, ab, gone)
			per := ab.Purpose.TeamCounters
			if per <= 0 {
				per = ab.Purpose.TeamPump.Power
			}
			if added := times * per * reached; added > bestAdded {
				best, bestTimes, bestAdded = ab.Purpose, times, added
			}
		}
	}
	// #9101: or one creature's own pump (self_pumps.go).
	if i, pw, tg, kw := st.selfPumpGrowth(seat, theirs, gone); i >= 0 && pw > bestAdded {
		out := slices.Clone(theirs)
		cp := *theirs[i]
		cp.Power += pw
		cp.Toughness += tg
		if len(kw) > 0 {
			cp.Abilities = append(slices.Clone(theirs[i].Abilities), kw...)
		}
		out[i] = &cp
		return out
	}
	if best == nil {
		return theirs
	}
	out := make([]*protocol.CardView, len(theirs))
	for i, c := range theirs {
		out[i] = c
		n := growthPower(best, c)
		if n <= 0 {
			continue
		}
		cp := *c
		cp.Power += bestTimes * n
		if best.TeamCounters > 0 {
			cp.Toughness += bestTimes * n
		} else {
			cp.Toughness += bestTimes * best.TeamPump.Toughness
			cp.Abilities = append(slices.Clone(c.Abilities), best.TeamPump.Keywords...)
		}
		out[i] = &cp
	}
	return out
}

// growthPower is the power one activation of a row declaring pp adds to
// creature c: 0 when it does not reach c.
func growthPower(pp *protocol.PurposeView, c *protocol.CardView) int {
	if pp == nil {
		return 0
	}
	if pp.TeamCounters > 0 {
		if pp.TeamSubtype != "" && !hasSubtypeWord(c, strings.ToLower(pp.TeamSubtype)) {
			return 0
		}
		return pp.TeamCounters
	}
	tp := pp.TeamPump
	switch {
	case tp == nil || tp.Power <= 0 || pp.TeamPumpPerCreature:
		return 0
	case pp.TeamPumpSubtype != "" && !hasSubtypeWord(c, strings.ToLower(pp.TeamPumpSubtype)):
		return 0
	case pp.TeamPumpExceptSubtype != "" && hasSubtypeWord(c, strings.ToLower(pp.TeamPumpExceptSubtype)):
		return 0
	case pp.TeamPumpMinPower > 0 && c.Power < pp.TeamPumpMinPower:
		return 0
	}
	return tp.Power
}

// growthTimes is how many times seat can pay for ab, a row of src, on
// its next turn.
func (st *state) growthTimes(seat string, src *protocol.CardView, ab *protocol.ActivatedAbilityView, gone []map[string]bool) int {
	if ab.LoyaltyCost != nil || ab.Exhausted || ab.PowerUpUsed || ab.OnceUsed || ab.CantActivate != "" || ab.BoastBlocked != "" {
		return 0
	}
	// "Activate only during your turn" is unmet now and met then.
	if ab.ConditionUnmet && !strings.Contains(strings.ToLower(ab.Label), "during your turn") {
		return 0
	}
	cost := ab.ManaCost
	if ab.ChargedManaCost != nil {
		cost = *ab.ChargedManaCost
	}
	if strings.Contains(cost, "X") {
		return 0
	}
	mv := parseManaCost(cost, 0).total()
	if mv <= 0 {
		return 0
	}
	most := -1 // no other limit than the mana
	if ab.TapCost || ab.SacrificeSelf || ab.LifeCost > 0 || ab.EnergyCost > 0 || ab.DiscardCostN > 0 ||
		ab.CounterCostN > 0 || ab.CrewCost > 0 || ab.MillCost > 0 {
		most = 1
	}

	active := st.view.Turn.ActiveSeat
	theirTurn := active >= 0 && active < len(st.view.Seats) && st.isActive(seat)
	mana := 0
	makes := map[string]int{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat || isCreature(c) || (theirTurn && c.Tapped) ||
			(c.InstanceID == src.InstanceID && (ab.TapCost || ab.SacrificeSelf)) ||
			slices.ContainsFunc(gone, func(m map[string]bool) bool { return m[c.InstanceID] }) {
			continue
		}
		n := repeatableMana(c)
		if n == 0 && slices.ContainsFunc(c.ManaAbilities, func(m protocol.ManaAbilityView) bool { return !m.AddsNoMana }) {
			n = 1 // a Treasure
		}
		if n > 0 {
			makes[c.InstanceID] = n
			mana += n
		}
	}

	so := ab.SacrificeOptions
	if so == nil {
		if n := mana / mv; most < 0 || n < most {
			return n
		}
		return most
	}
	if so.All || so.CountFromX {
		return 0
	}
	// What can go to the sacrifice, the ones that make the least first.
	var spare []int
	for _, id := range so.Cards {
		if c := st.bf[id]; c != nil && !isCreature(c) {
			spare = append(spare, makes[id])
		}
	}
	slices.Sort(spare)
	each := max(so.Min, 1)
	n := 0
	for most < 0 || n < most {
		if len(spare) < each {
			break
		}
		for _, m := range spare[:each] {
			mana -= m
		}
		spare = spare[each:]
		if mana < (n+1)*mv {
			break
		}
		n++
	}
	return n
}
