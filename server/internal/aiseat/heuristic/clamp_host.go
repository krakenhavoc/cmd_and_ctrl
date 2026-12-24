package heuristic

import (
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
//     (judged-7a8f723e-1465-s2). A host is now ranked by this turn's attack
//     with the grant and by how near the clamp brings it to dying, as
//     attach_host.go ranks a first equip whose grant is a buff, less the
//     host's worth when the point of power puts it in range of an opposing
//     planeswalker's sweep (Satya under Elspeth, Sun's Champion:
//     judged-387f4bf0-1478-s3).
//   - An equip that adds nothing to an attack this turn is priced at
//     clampFodderValue, under the casts.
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
		_, n := p.crackBackThreat(&s, blockers)
		return n
	}
	more := killers(without) - killers(home)
	return p.cfg.CrackBackDeath * float64(max(more, 0)) / float64(len(st.opps))
}

// returnsItself reports whether c comes back to the battlefield after it
// dies by an ability of its own: undying, persist, or a triggered row that
// declares returns_source (Bloodghast).
func returnsItself(c *protocol.CardView) bool {
	if c.IsToken {
		return false
	}
	if hasKeyword(c, "undying") && c.Counters["+1/+1"] == 0 || hasKeyword(c, "persist") && c.Counters["-1/-1"] == 0 {
		return true
	}
	return slices.ContainsFunc(c.AbilityRows, func(r protocol.AbilityRowView) bool {
		return r.Kind == "triggered" && r.Purpose != nil && r.Purpose.ReturnsSource == "battlefield"
	})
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
	grant, _ := readEquipGrant(src)
	pump := &protocol.PumpView{Power: grant.power, Toughness: grant.toughness}
	attack := func(c *protocol.CardView) (float64, bool) {
		g, lethal := p.pumpAttackGain(st, c, pump)
		return max(g, 0), lethal
	}
	v, why := flat, "equip onto a host it does not kill"
	mine, lethal := attack(target)
	if !lethal && st.strandsHeldInstant(st.moveManaCost(m)) {
		return clampStrandsAnswer, "equip declined: it draws nothing now and spends a held instant's mana", true
	}
	if mine <= 0 {
		v, why = min(v, clampFodderValue), "equip onto a host with no attack to add to"
	}
	if h := st.attach.hostOf(src); h == nil || h.Controller != st.me || !isCreature(h) {
		gain := func(c *protocol.CardView, attack float64) float64 {
			return attack + p.clampDeathDraws(st, c, drop, draws) - st.grantSweepRisk(c, pump)
		}
		own, best := gain(target, mine), 0.0
		var ids []string
		if row.LegalTargets != nil {
			ids = row.LegalTargets.Cards
		}
		for _, c := range st.ownHosts(ids, src.InstanceID) {
			if c.Toughness-c.DamageMarked > drop {
				a, _ := attack(c)
				best = max(best, gain(c, a))
			}
		}
		if best > own {
			v, why = v-(best-own), "equip onto a host it does not kill (a better one for it)"
		}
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
	for _, w := range st.bf {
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

// clampDeathDraws is the clamp's draw on a host it leaves alive: likelier
// the less toughness the host has left. A commander is not put in the way
// of dying for it.
func (p *Policy) clampDeathDraws(st *state, c *protocol.CardView, drop, draws int) float64 {
	left := c.Toughness - c.DamageMarked - drop
	if c.IsCommander || left <= 0 {
		return 0
	}
	return clampDeathShare * max(p.drawsValue(st, float64(draws), nil), 0) / float64(left)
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
	for _, o := range st.bf {
		if o.Controller == st.me && isCreature(o) && !o.IsCommander && o.InstanceID != c.InstanceID && !slices.Contains(paid, o.InstanceID) {
			return st.w.Hand * float64(draws)
		}
	}
	return 0
}
