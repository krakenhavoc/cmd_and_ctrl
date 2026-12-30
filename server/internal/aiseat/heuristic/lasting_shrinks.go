package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// lasting_shrinks.go is #8557's Config.PriceLastingShrinks: a pick whose
// clause puts -1/-1 counters on it (target purpose `lasting` "harm" with a
// `pump` of -N/-N) is removal only when the counters kill it.
//
// Yawgmoth, Thran Physician's "put a -1/-1 counter on up to one target
// creature" declared AnswerRemove and no target entry, so every opposing
// creature was priced as removed. At seed 9700304 round 6 the bot
// sacrificed its commander for the counter on a 6/5 Covetous Dragon at
// +6.81 and priced the 1/1 Pest the counter kills lowest, at -2.28
// (judged-f4c94d59-1029-s0).
//
// With the switch on:
//
//   - at an opponent's creature the counters kill (toughness N or less,
//     CR 704.5f, or marked damage made lethal, CR 704.5g), the pick keeps
//     the removal price;
//   - at one they don't, it is worth the power and toughness they take, at
//     RemovalConfidence;
//   - at the bot's own creature, it costs what shrinkLoss says the
//     counters cost there, and with Config.TeamLosses at the teammate's
//     too (#8620).
//
// Off (the baseline and `heuristic-without:PriceLastingShrinks`) the pick
// keeps the price it had before the rows declared their counters: an
// opposing pick removed.

// lastingShrink is the -1/-1 counters a declared lasting harm puts on its
// pick, nil for any other entry.
func lastingShrink(e *protocol.TargetPurposeView) *protocol.PumpView {
	if e == nil || e.Lasting != targetHarm || e.UntilEndOfTurn != "" || e.Pump == nil || e.Pump.Toughness >= 0 {
		return nil
	}
	return e.Pump
}

// lastingShrinkValue prices pick t by the counters its entry declares. ok
// is false for an entry that declares none, a pick that is not a creature
// on the battlefield, and with the switch off.
func (p *Policy) lastingShrinkValue(st *state, t targetRef, e *protocol.TargetPurposeView) (float64, bool) {
	pump := lastingShrink(e)
	if !p.cfg.PriceLastingShrinks || pump == nil || t.Kind == "player" {
		return 0, false
	}
	c := st.bf[t.ID]
	if c == nil || !isCreature(c) {
		return 0, false
	}
	if c.Controller == st.me || p.teamLossCard(st, c) {
		return -p.shrinkLoss(st, c, -pump.Toughness), true
	}
	if p.cfg.PriceStackDoom {
		// data180: counters already on the stack at c come first. Seed
		// 18010009 put three of Yawgmoth's counters on a creature the
		// first one killed, sacrificing a creature and paying a life for
		// each of the two that fizzled.
		if h, ok := st.stackHarmTo(c, p.cfg.PriceStackRemoval, p.cfg.AbilitiesOnStack); ok && h.shrink > 0 {
			after := *c
			after.Toughness -= h.shrink
			after.DamageMarked += h.damage
			if h.exiled || h.removed || shrinkKills(c, &protocol.PumpView{Toughness: -h.shrink}) ||
				(after.Toughness <= after.DamageMarked && !hasKeyword(c, "indestructible")) {
				return 0, true
			}
			c = &after
		}
	}
	if shrinkKills(c, pump) {
		return st.cardTargetValue(p.cfg, c.InstanceID), true
	}
	shrunk := *c
	shrunk.Power = max(c.Power+pump.Power, 0)
	shrunk.Toughness = c.Toughness + pump.Toughness
	return max(st.w.CreatureValue(c)-st.w.CreatureValue(&shrunk), 0) * p.cfg.RemovalConfidence, true
}
