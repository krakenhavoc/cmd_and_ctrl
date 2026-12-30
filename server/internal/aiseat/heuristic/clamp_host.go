package heuristic

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_host.go is #7619: where a clamp (an Equipment that lowers its
// host's toughness and draws when the host dies, clampRows) goes, what it
// is worth holding on to, and which X/1 it may kill. Four switches.
//
// Config.ClampHostByGain prices an equip onto a creature the clamp does
// not kill:
//
//   - ClampKillsFirst's cap was compared with ActivateBase alone, before
//     OwnPermanentTarget was added, so a kill worth more than 0.55 capped
//     nothing: Trostani at +0.90 beat a Human token at +0.70
//     (judged-ac3bec77-613-s1). The cap now meets the whole price.
//   - Every surviving host was the same flat price, so the first one listed
//     won: a summoning-sick Gonti over a Silent-Blade Oni that could attack
//     (judged-7a8f723e-1465-s2). A host is now priced by this turn's attack
//     with the grant and by how near the clamp brings it to dying, less the
//     host's worth when the point of power puts it in range of an opposing
//     planeswalker's sweep (Satya under Elspeth, Sun's Champion:
//     judged-387f4bf0-1478-s3).
//   - A move between two of the bot's creatures is worth only what the new
//     host gains over the one it leaves.
//   - An equip that adds no attack this turn is at most clampFodderValue,
//     under the casts, and only a host it leaves with one toughness, or a
//     bot with a sacrifice outlet, is worth that: a summoning-sick 3/3, or
//     a 5/5 that has no good attack, is left alone and the price is below
//     passing (Scion of Calamity three times in one game, seed 7862001). A
//     point of damage is worth less than a Clue's card
//     (judged-a484f6a6-791-s1).
//   - An equip that would spend the mana that pays for an instant in hand
//     is priced below passing, unless its point of power makes the attack
//     lethal (judged-bebcd802-2528-s2, judged-afd3cf5e-843-s2).
//
// Config.ClampFodderReturns charges an X/1 that comes back from the
// graveyard by itself (Bloodghast, undying) the share a bounced permanent
// costs, and not its rows, which come back with it
// (judged-507a68ad-927-s2, whose frozen view lacks the declaration).
//
// Config.ClampKeepsUseful keeps the X/1s the bot needs: one whose block
// keeps an opponent's next swing from killing the bot is charged for that
// death, and of two equal bodies the one that makes mana is killed last.
//
// Config.SacrificeReadsClamps reads the clamp in a sacrifice paid as a
// cost: the creature that wears it draws its cards, and the clamp itself is
// worth the cards its next kill draws while the bot has a creature for it.
// Deadly Dispute took Skullclamp over the Delighted Halfling that wore it
// (judged-e722502e-419-s3).

// clampDeathShare is the chance that a clamped creature with one toughness
// left dies while it wears the clamp. More toughness divides it.
const clampDeathShare = 0.25

// clampSweepShare is the chance that an opponent whose planeswalker can
// sweep the clamped host away does it for that host.
const clampSweepShare = 0.5

// clampManaEdge is what a mana creature costs a clamp over the same body
// without the mana: enough to order the two, too little to stop a kill.
const clampManaEdge = 0.10

// clampStrandsAnswer is the price of an equip that draws nothing now and
// spends the mana an instant in hand needs: below passing.
const clampStrandsAnswer = -0.10

// clampKillValue is what killing the bot's creature c with a clamp that
// draws `draws` cards is worth.
func (p *Policy) clampKillValue(st *state, draws int, c *protocol.CardView) float64 {
	loss := p.clampLoss(st, c)
	if p.cfg.ClampKeepsUseful {
		loss += p.neededBlockCost(st, c)
		if len(c.ManaAbilities) > 0 {
			loss += clampManaEdge
		}
	}
	return p.drawsValue(st, float64(draws), nil) - loss
}

// neededBlockCost is Config.CrackBackDeath for each opponent whose swing
// kills the bot with c gone and does not with c home (crack_back.go),
// shared among the opponents as crackCost shares it. The blockers' lifelink
// counts: combat damage is dealt all at once (CR 510.2) with lifelink's
// life as part of it (CR 120.3f), before the bot is checked for 0 life
// (CR 704.3), so at 18 life three lifelinking blockers for nine outlive 18
// unblocked damage (judged-d436a2df-2265-s0).
func (p *Policy) neededBlockCost(st *state, c *protocol.CardView) float64 {
	if len(st.opps) == 0 || st.myEval == nil {
		return 0
	}
	// #7962: a clamp's moves ask this of every creature for every host it
	// could go to, so each creature is asked once a state.
	m := st.crackMemo()
	if m != nil {
		if v, ok := m.needed[neededKey{p, c.InstanceID}]; ok {
			return v
		}
	}
	v := p.neededBlockCostNow(st, m, c)
	if m != nil {
		if m.needed == nil {
			m.needed = map[neededKey]float64{}
		}
		m.needed[neededKey{p, c.InstanceID}] = v
	}
	return v
}

// neededKey is one creature neededBlockCost was asked of.
type neededKey struct {
	p  *Policy
	id string
}

// neededBlockCostNow is neededBlockCost, asked afresh but for the read with
// every blocker home, which m keeps.
func (p *Policy) neededBlockCostNow(st *state, m *crackMemoState, c *protocol.CardView) float64 {
	home := homeBlockers(st)
	without := slices.DeleteFunc(slices.Clone(home), func(b *protocol.CardView) bool { return b.InstanceID == c.InstanceID })
	if len(without) == len(home) {
		return 0
	}
	killers := func(blockers []*protocol.CardView) int {
		s, ev := *st, *st.myEval
		for _, b := range blockers {
			if hasKeyword(b, "lifelink") {
				ev.Life += combatPower(b)
			}
		}
		s.myEval = &ev
		return p.crackBackKillers(&s, blockers)
	}
	now, ok := 0, false
	if m != nil {
		now, ok = m.homeKillers[p]
	}
	if !ok {
		now = killers(home)
		if m != nil {
			if m.homeKillers == nil {
				m.homeKillers = map[*Policy]int{}
			}
			m.homeKillers[p] = now
		}
	}
	if now >= len(st.opps) {
		return 0 // each of them kills already
	}
	more := killers(without) - now
	return p.cfg.CrackBackDeath * float64(max(more, 0)) / float64(len(st.opps))
}

// returnsAfterDeath reports whether c comes back to the battlefield after it
// dies by an ability of its own: undying, persist, or a triggered row that
// declares returns_source (returnsByItself, block_returns.go: Bloodghast).
func returnsAfterDeath(c *protocol.CardView) bool {
	if c.IsToken {
		return false
	}
	return hasKeyword(c, "undying") && c.Counters["+1/+1"] == 0 ||
		hasKeyword(c, "persist") && c.Counters["-1/-1"] == 0 || returnsByItself(c)
}

// clampHostValue prices an equip of the clamp src onto one of the bot's
// creatures that survives it. flat is what the equip was priced before. ok
// is false when the rule does not apply. The caller has already refused the
// moves between two hosts that gain nothing (idleEquip).
func (p *Policy) clampHostValue(st *state, src *protocol.CardView, cp activateParams, m legal.Move, flat float64) (float64, string, bool) {
	if !p.cfg.ClampHostByGain || src == nil || src.Controller != st.me {
		return 0, "", false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !row.Equip {
		return 0, "", false
	}
	drop, draws, ok := clampRows(src)
	target := equipTarget(st, cp)
	if !ok || target == nil || target.Controller != st.me || !isCreature(target) || target.Toughness-target.DamageMarked <= drop {
		return 0, "", false
	}
	if n, out := p.deathDrawsDeck(st, target, src); out {
		// #10232 (clamp_death_library.go): its death would draw the bot out.
		return min(clampStrandsAnswer, p.cfg.PassThreshold-0.1), fmt.Sprintf("equip declined: %s's death would draw %d from a library of %d (CR 704.5b)", target.Name, n, st.seat.Library.Count), true
	}
	if n, under := p.equipDigsUnderFloor(st, target, src); under {
		return min(clampStrandsAnswer, p.cfg.PassThreshold-0.1), fmt.Sprintf("equip declined: %s's death would draw %d of a library of %d, under its floor", target.Name, n, st.seat.Library.Count), true
	}
	grant, _ := readEquipGrant(src)
	pump := &protocol.PumpView{Power: grant.power, Toughness: grant.toughness}
	attack := func(c *protocol.CardView) (float64, bool) {
		g, lethal := p.pumpAttackGain(st, c, pump)
		g = max(g, 0)
		if c.IsCommander {
			// Commander damage counts it too, as attach_host.go has it.
			g *= 1 + attachCommanderShare
		}
		return g, lethal
	}
	mine, lethal := attack(target)
	if !lethal && st.strandsHeldInstant(st.moveManaCost(m)) {
		return clampStrandsAnswer, "equip declined: it draws nothing now and spends a held instant's mana", true
	}
	gain := mine + p.clampDeathDraws(st, target, drop, draws) - st.grantSweepRisk(target, pump)
	if h := st.attach.hostOf(src); h != nil && h.Controller == st.me && isCreature(h) {
		// A move: the host it leaves has the same things from the clamp.
		bare := *h
		bare.Power -= grant.power
		bare.Toughness -= grant.toughness
		had, _ := attack(&bare)
		gain -= had + p.clampDeathDraws(st, &bare, drop, draws)
	}
	v, why := min(gain, flat), "equip onto a host it does not kill"
	if mine <= 0 {
		v = min(v, clampFodderValue)
	}
	if v <= p.cfg.PassThreshold {
		return min(v, clampStrandsAnswer), "equip declined: it adds nothing to an attack and its host is not near dying", true
	}
	if cv, ok := p.clampSurvivorValue(st, src, cp, p.cfg.PassThreshold); ok && cv < v {
		v, why = cv, "equip onto a host it does not kill while another draws"
	}
	return v, why, true
}

// grantSweepRisk is what pump exposes the bot's creature c to: the worth of
// c, by clampSweepShare, when an opposing planeswalker has the loyalty for a
// declared sweep that takes c with the pump and not without it (Elspeth,
// Sun's Champion's "power 4 or greater").
func (st *state) grantSweepRisk(c *protocol.CardView, pump *protocol.PumpView) float64 {
	up := pumped(c, []*protocol.PurposeView{{Pump: pump}})
	most := 0.0
	for _, w := range st.bfCards() {
		if w.Controller == st.me || !isType(w, "planeswalker") {
			continue
		}
		for i := range w.ActivatedAbilities {
			a := &w.ActivatedAbilities[i]
			if a.LoyaltyCost == nil || *a.LoyaltyCost >= 0 || w.Counters["loyalty"]+*a.LoyaltyCost < 0 || a.Purpose == nil || a.Purpose.Sweep == nil {
				continue
			}
			most = max(most, st.sweepRemoves(up, a.Purpose.Sweep, w.Controller, 0)-st.sweepRemoves(c, a.Purpose.Sweep, w.Controller, 0))
		}
	}
	return clampSweepShare * most * st.permanentValue(c)
}

// clampDeathDraws is the clamp's draw on a host it leaves alive: the less
// toughness the host has left the likelier, by its square, so a host left
// with one is worth the mana and a 3/3 is not. A sacrifice outlet of the
// bot's makes any host as likely to die as that one. A commander is not put
// in the way of dying for it. A host a delayed trigger sacrifices this turn
// draws for certain, and one it exiles or returns to hand never does
// (leavesThisTurn, #7865).
func (p *Policy) clampDeathDraws(st *state, c *protocol.CardView, drop, draws int) float64 {
	switch st.leavesThisTurn(p.cfg, c) {
	case "sacrifice":
		return max(p.drawsValue(st, float64(draws), nil), 0)
	case "exile", "hand":
		return 0
	}
	left := c.Toughness - c.DamageMarked - drop
	if c.IsCommander || left <= 0 {
		return 0
	}
	if st.ownsSacrificeOutlet() {
		left = 1
	}
	return clampDeathShare * max(p.drawsValue(st, float64(draws), nil), 0) / float64(left*left)
}

// ownsSacrificeOutlet reports whether the bot controls a permanent that
// sacrifices a creature for no mana.
func (st *state) ownsSacrificeOutlet() bool {
	for _, c := range st.bfCards() {
		if c.Controller == st.me && hasSacrificeOutlet(c) {
			return true
		}
	}
	return false
}

// strandsHeldInstant reports whether spending `spent` of the bot's open
// mana leaves an instant or flash card in its hand unpayable that the mana
// pays for now, by mana value.
func (st *state) strandsHeldInstant(spent int) bool {
	hand := st.seatHand()
	for i := range hand {
		c := &hand[i]
		if isLand(c) || !isType(c, "instant") && !hasKeyword(c, "flash") {
			continue
		}
		if mv := manaValue(c.ManaCost, 0); mv <= st.myMana && mv > st.myMana-spent {
			return true
		}
	}
	return false
}

// clampSacrificeCredit is what the bot's clamps add to a move that
// sacrifices `ids` as its cost: the cards a clamped creature draws as it
// dies, less the cards a clamp given up would have drawn (clampWorth). A
// creature dying anyway draws them either way.
func (p *Policy) clampSacrificeCredit(st *state, ids []string) float64 {
	if !p.cfg.SacrificeReadsClamps {
		return 0
	}
	v := 0.0
	for _, id := range ids {
		c := st.bf[id]
		if c == nil || c.Controller != st.me {
			continue
		}
		keep := 1 - p.dyingAnyway(st, c)
		if isCreature(c) {
			if n := st.clampsOn(c); n > 0 {
				v += keep * p.drawsValue(st, float64(n), nil)
			}
		}
		v -= keep * st.clampWorth(c, ids)
	}
	return v
}

// clampWorth is what a clamp of the bot's is worth over its board value
// while the bot has a creature for it to kill, other than its commander and
// what the same payment takes: the cards that kill draws.
func (st *state) clampWorth(c *protocol.CardView, paid []string) float64 {
	if !isEquipment(c) {
		return 0
	}
	_, draws, ok := clampRows(c)
	if !ok {
		return 0
	}
	for _, o := range st.bfCards() {
		if o.Controller == st.me && isCreature(o) && !o.IsCommander && o.InstanceID != c.InstanceID && !slices.Contains(paid, o.InstanceID) {
			return st.w.Hand * float64(draws)
		}
	}
	return 0
}
