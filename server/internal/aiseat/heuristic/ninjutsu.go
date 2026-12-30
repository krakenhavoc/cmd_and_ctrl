package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ninjutsu.go — #6808: the price of ninjutsu and commander ninjutsu
// (CR 702.49a, 702.49c). Until #6808 every ninjutsu row reached the
// activation scorer as a flat ActivateBase (+0.50), which no combat
// window's bar clears, so dimir-ninjas had a ninjutsu on offer 222
// times in 40 games and never used one.
//
// The swap is priced by what it changes:
//
//   - the Ninja's body comes onto the battlefield, priced as casting it
//     would be (resolvedValueFor), less the card it spends from hand; a
//     Ninja that enters as a copy (Sakashima's Student) is priced as the
//     best creature it could copy (Config.NinjutsuPassBar, #6879);
//   - before combat damage (the declare-blockers step), the Ninja deals
//     its damage in place of the returned attacker's, and its own
//     "deals combat damage to a player" triggers fire in place of the
//     returned attacker's: one card's worth (Weights.Hand) for each
//     triggered row a Ninja carries (hitTriggers);
//   - the returned attacker comes back as a card in hand, at the share
//     of itself a returned permanent costs (selfReturnCost), all of a
//     token;
//   - the mana the ninjutsu cost saves over casting the Ninja, and over
//     the commander tax when it comes from the command zone.
//
// After combat damage the damage and the triggers are gone, and the
// Ninja could still be cast in the main phase without returning
// anything, so only the mana saved and the returned attacker are left
// to price: the body alone is worth it only when the ninjutsu is much
// cheaper than the cast (a commander's tax, a seven-drop for {U}{B}).
//
// A swap that turns a lethal unblocked attack into one that is not is
// declined outright. With Config.NinjutsuReadsDoubleStrike (#8311) both
// the kill check and the damage term count a double striker's hit twice.

// ninjutsuDeclined is the score of a swap that throws away a kill.
const ninjutsuDeclined = -1.0

// ninjutsuSource reports whether the activation is a ninjutsu row of a
// card in the bot's hand or command zone: the card, its row, and true.
func (st *state) ninjutsuSource(cp activateParams) (*protocol.CardView, *protocol.ActivatedAbilityView, bool) {
	if len(cp.ReturnIDs) != 1 {
		return nil, nil, false
	}
	card := st.mine[cp.SourceCardID]
	if card == nil || !isCreature(card) {
		return nil, nil, false
	}
	var row *protocol.ActivatedAbilityView
	for i := range card.ZoneAbilities {
		if card.ZoneAbilities[i].Index == cp.AbilityIndex {
			row = &card.ZoneAbilities[i]
			break
		}
	}
	if row == nil || !strings.Contains(strings.ToLower(row.Label), "ninjutsu") {
		return nil, nil, false
	}
	return card, row, true
}

// ninjutsuValue prices one ninjutsu move (see the file comment). ok is
// false for any activation that is not a ninjutsu of the bot's own.
func (p *Policy) ninjutsuValue(st *state, cp activateParams) (float64, string, bool) {
	ninja, row, ok := st.ninjutsuSource(cp)
	if !ok {
		return 0, "", false
	}
	ret := st.bf[cp.ReturnIDs[0]]
	if ret == nil {
		return 0, "", false
	}
	beforeDamage := st.step == "declare_blockers"
	if beforeDamage && st.ninjutsuLosesKill(ninja, ret, p.cfg.NinjutsuReadsDoubleStrike) {
		return ninjutsuDeclined, "ninjutsu declined: the returned attacker's damage is lethal and the Ninja's is not", true
	}

	saved := manaValue(ninja.ManaCost, 0) - manaValue(row.ManaCost, 0)
	if ninja.IsCommander {
		saved += 2 * st.seat.CommanderCasts[ninja.InstanceID]
	}
	manaV := p.cfg.SpellPerMana * float64(saved)
	returnV := st.selfReturnCost(ret)

	if !beforeDamage {
		v := manaV - returnV
		return v, "ninjutsu after combat damage: the mana it saves over a cast", true
	}

	body := p.resolvedValueFor(st, ninja, 0, castPurpose(ninja, castParams{}), false, false) - st.w.Hand
	power := combatPower(ninja)
	if p.cfg.NinjutsuPassBar && entersAsCopy(ninja) {
		// #6879: Sakashima's Student is a 0/0 in hand; it enters as a
		// copy of the best creature on the battlefield.
		cv, cp, ok := st.bestCopyBody(ret)
		if !ok {
			return ninjutsuDeclined, "ninjutsu declined: nothing for the Ninja to copy", true
		}
		body, power = cv-st.w.Hand, cp
	}
	retHit := combatPower(ret)
	if p.cfg.NinjutsuReadsDoubleStrike {
		// #8311: a double striker's hit is twice its power, on both
		// sides of the swap (hitDamage).
		retHit = hitDamage(ret)
		if hasKeyword(ninja, "double strike") {
			power *= 2
		}
	}
	damage := float64(power-retHit) * p.cfg.DamageToOpponent
	trigger := st.w.Hand * float64(hitTriggers(ninja)-hitTriggers(ret))
	return body + damage + trigger + manaV - returnV, "ninjutsu: swap an unblocked attacker for the Ninja and its hit", true
}

// hitTriggers is how many "deals combat damage to a player" triggers a
// creature's connection fires, read as its triggered rows when it is a
// Ninja with power: a Ninja's triggered row is, card for card, its hit
// trigger. Any other creature counts none, so a creature given ninjutsu
// by Satoru Umezawa is priced by its body, and a returned Ninja (Yuriko
// sent back for a Mistblade Shinobi) gives up the hit it would have had.
func hitTriggers(c *protocol.CardView) int {
	if c == nil || combatPower(c) <= 0 || !strings.Contains(c.TypeLine, "Ninja") {
		return 0
	}
	n := 0
	for _, r := range c.AbilityRows {
		if r.Kind == "triggered" {
			n++
		}
	}
	return n
}

// ninjutsuLosesKill reports whether the bot's unblocked attackers at
// ret's defending player deal lethal damage now and would not with
// ninja in ret's place. With doubles (#8311, Config.NinjutsuReadsDoubleStrike)
// a double striker's hit is twice its power (hitDamage): Goldspan Dragon
// given Sunhome's double strike is 8 at a seat on 7, not 4, and Orochi
// Soul-Reaver's 5 in its place is no kill.
func (st *state) ninjutsuLosesKill(ninja, ret *protocol.CardView, doubles bool) bool {
	hit := combatPower
	if doubles {
		hit = hitDamage
	}
	target := ret.AttackingTarget
	ev := st.evals[target]
	if target == "" || ev == nil || ev.Life <= 0 {
		return false
	}
	blocked := map[string]bool{}
	for _, c := range st.bfCards() {
		if c.BlockingTarget != "" {
			blocked[c.BlockingTarget] = true
		}
		for _, id := range c.BlockingTargets {
			blocked[id] = true
		}
	}
	total := 0
	for _, c := range st.bfCards() {
		if c.Controller == st.me && c.AttackingTarget == target && !blocked[c.InstanceID] {
			total += hit(c)
		}
	}
	return total >= ev.Life && total-hit(ret)+hit(ninja) < ev.Life
}

// ninjutsuNow reports whether m is a ninjutsu of the bot's own in the
// declare-blockers step that gains a hit, under Config.NinjutsuPassBar
// (#6879). That swap is offered once: after combat damage the hit is
// gone, so holding it for a later window buys nothing, and
// InstantThreshold's premium for holding mana counted a wait that does
// not exist. Mistblade Shinobi's {U} swap, priced about +1 (its body is
// a 1/1 and its hit one card's worth), was taken 0 of 77 times on table
// E under the 1.50 bar; Moon-Circuit Hacker's 2 of 28.
//
// It gains a hit when the Ninja brings more hit triggers than the
// attacker it returns, or enters as a copy (Sakashima's Student). A
// swap of one Ninja's hit for another's (Yuriko sent back for
// Mistblade) gains only the mana it saves, and keeps the instant bar.
func (p *Policy) ninjutsuNow(st *state, m legal.Move) bool {
	if !p.cfg.NinjutsuPassBar || !p.cfg.PriceNinjutsu || m.Kind != legal.KindActivate || st.step != "declare_blockers" {
		return false
	}
	cp := decode[activateParams](m.Params)
	ninja, _, ok := st.ninjutsuSource(cp)
	if !ok {
		return false
	}
	ret := st.bf[cp.ReturnIDs[0]]
	return ret != nil && (entersAsCopy(ninja) || hitTriggers(ninja) > hitTriggers(ret))
}

// entersAsCopy reports whether c enters as a copy of another permanent:
// the static row the catalog's "enters as a copy" replacement stamps
// (effects.EntersAsCopyOf's RowLabel), the way ninjutsuSource reads a
// ninjutsu row by its label.
func entersAsCopy(c *protocol.CardView) bool {
	for _, r := range c.AbilityRows {
		if strings.HasPrefix(r.Label, "May enter as a copy of") {
			return true
		}
	}
	return false
}

// bestCopyBody is the creature on the battlefield a copy entering now
// would take (copyTargetValue's pick: any controller's, not `except`,
// not a legend the bot already has): its value and power, and false
// with none.
func (st *state) bestCopyBody(except *protocol.CardView) (float64, int, bool) {
	best, power, ok := 0.0, 0, false
	for _, c := range st.bfCards() {
		if !isCreature(c) || c == except || st.legendaryIControl(c) {
			continue
		}
		if v, _ := st.copyTargetValue([]string{c.InstanceID}, func(string) *protocol.CardView { return c }); !ok || v > best {
			best, power, ok = v, combatPower(c), true
		}
	}
	return best, power, ok
}
