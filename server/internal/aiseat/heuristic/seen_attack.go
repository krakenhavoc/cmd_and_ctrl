package heuristic

import (
	"maps"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// seen_attack.go is #9457's two attack reads of a seen hand card (the
// #8362 look-ahead series, ADR 0247 §3), after #9262's seen fog
// (seen_fog.go):
//
//   - Config.AttackReadsSeenRemoval: lethalPushAs prices an all-in swing
//     at a seat without the attackers that seat's seen instant removal
//     takes. A Swords to Plowshares the bot has seen in that hand, with a
//     Plains open, takes the 6/6 out of the kill before a blocker is
//     assigned. Each removal spell takes the biggest attacker it can hit:
//     one without hexproof or shroud, and, for damage removal, one whose
//     toughness the damage reaches. Spells are taken cheapest first while
//     the seat's open mana pays for all of them together.
//   - Config.AttackReadsSeenFlash: a flash creature seen in that hand, its
//     cost within the seat's open mana, is one more blocker for the kill
//     and for the two-turn race's NOW (defenderBlockers reads the
//     battlefield only). The race's NEXT and crack-back still read the
//     battlefield, so the flash creature is not counted blocking next
//     turn or swinging back.
//
// Each window reads its seat's own pool of open mana; a seat holding a
// fog, a removal spell and a flash creature is read as able to cast any
// one of them, and the reads don't share that mana between them.
//
// Only what the seat has been shown is read: a hand card without
// KnownByYou, a library and another seat's hand never are
// (seen_attack_internal_test.go).

// seenHand is the hand cards of seat the bot's seat has been shown, in
// the order the view lists them. The bot's own seat has none.
func (st *state) seenHand(seat string) []*protocol.CardView {
	if seat == st.me {
		return nil
	}
	var out []*protocol.CardView
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID != seat {
			continue
		}
		for j := range s.Hand.Cards {
			if c := &s.Hand.Cards[j]; c.KnownByYou && c.Name != "" && c.ManaCost != "" {
				out = append(out, c)
			}
		}
	}
	return out
}

// seenRemovalMode reports whether a removal spell's target mode lets it
// take an attacking creature.
func seenRemovalMode(mode string) bool {
	switch mode {
	case "creature", "any", "permanent", "nonland_permanent", "creature_or_planeswalker",
		"creature_or_artifact", "attacking_creature", "attacking_or_blocking_creature":
		return true
	}
	return false
}

// seenAffordable is cards, cheapest first, cut to the ones seat's open
// mana pays for together, each one also paid for by colour.
func (st *state) seenAffordable(seat string, cards []*protocol.CardView) []*protocol.CardView {
	slices.SortStableFunc(cards, func(a, b *protocol.CardView) int {
		return manaValue(a.ManaCost, 0) - manaValue(b.ManaCost, 0)
	})
	open := st.openManaOf(seat)
	var out []*protocol.CardView
	for _, c := range cards {
		mv := manaValue(c.ManaCost, 0)
		if mv > open || !st.knownCostPayable(seat, c.ManaCost) {
			continue
		}
		open -= mv
		out = append(out, c)
	}
	return out
}

// seenRemoval is the instant-speed removal spells seat holds that the bot
// has seen and that seat's open mana pays for, cheapest first.
func (st *state) seenRemoval(seat string) []*protocol.CardView {
	var cands []*protocol.CardView
	for _, c := range st.seenHand(seat) {
		if isRemovalSpell(c) && instantSpeed(c) && seenRemovalMode(c.TargetMode) {
			cands = append(cands, c)
		}
	}
	return st.seenAffordable(seat, cands)
}

// withoutSeenRemovalTargets is attackers less the ones seat's seen removal
// takes, each spell the biggest attacker it can hit. attackers itself is
// not changed.
func (st *state) withoutSeenRemovalTargets(seat string, attackers []*protocol.CardView) []*protocol.CardView {
	rest, _ := st.seenRemovalTakes(seat, attackers)
	return rest
}

// seenRemovalTakes splits attackers into the ones seat's seen removal
// leaves and the ones it takes, each spell the biggest attacker it can
// hit. attackers itself is not changed.
func (st *state) seenRemovalTakes(seat string, attackers []*protocol.CardView) (rest, taken []*protocol.CardView) {
	spells := st.seenRemoval(seat)
	if len(spells) == 0 || len(attackers) == 0 {
		return attackers, nil
	}
	rest = slices.Clone(attackers)
	for _, s := range spells {
		dmg := removalDamage(s.Purpose)
		best := -1
		for i, a := range rest {
			if hasKeyword(a, "hexproof") || hasKeyword(a, "shroud") {
				continue
			}
			if dmg > 0 && a.Toughness-a.DamageMarked > dmg {
				continue
			}
			if best < 0 || combatPower(a) > combatPower(rest[best]) {
				best = i
			}
		}
		if best >= 0 {
			taken = append(taken, rest[best])
			rest = slices.Delete(rest, best, best+1)
		}
	}
	return rest, taken
}

// raceWithoutSeenRemoval is the two-turn race's board for swing at seat
// under Config.AttackPlansReadSeenRemoval (#9967): the attackers seat's seen
// removal takes are gone from the swing, from committed and from the
// board the race reads for NEXT and the crack-back, as a borrowed
// creature is (raceStays). The state is a copy when anything is taken,
// so st's own memory is not mixed with it. ok is false when the removal
// takes the whole swing.
func (st *state) raceWithoutSeenRemoval(seat string, committed, swing []*protocol.CardView) (rs *state, rc, rsw []*protocol.CardView, ok bool) {
	rest, taken := st.seenRemovalTakes(seat, swing)
	if len(taken) == 0 {
		return st, committed, swing, true
	}
	cp := *st
	cp.borrowed = make(map[string]bool, len(st.borrowed)+len(taken))
	maps.Copy(cp.borrowed, st.borrowed)
	for _, c := range taken {
		cp.borrowed[c.InstanceID] = true
	}
	for _, c := range committed {
		if !cp.borrowed[c.InstanceID] || st.borrowed[c.InstanceID] {
			rc = append(rc, c)
		}
	}
	return &cp, rc, rest, len(rest) > 0
}

// seenFlashBlockers is the flash creatures seat holds that the bot has
// seen and that seat's open mana pays for, as the untapped blockers they
// would be once cast.
func (st *state) seenFlashBlockers(seat string) []*protocol.CardView {
	var cands []*protocol.CardView
	for _, c := range st.seenHand(seat) {
		if isCreature(c) && hasKeyword(c, "flash") {
			cands = append(cands, c)
		}
	}
	var out []*protocol.CardView
	for _, c := range st.seenAffordable(seat, cands) {
		b := *c
		b.Controller, b.Tapped = seat, false
		b.AttackingTarget, b.BlockingTarget, b.BlockingTargets = "", "", nil
		out = append(out, &b)
	}
	return out
}
