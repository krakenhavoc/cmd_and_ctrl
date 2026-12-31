package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_retarget.go is #7099's Config.PriceCopyRetargets: the bot's pick
// of a new target for a copy of a spell ("Choose new any target for the
// copy (or re-pick the same)": storm, Tempt with Mayhem, Twincast) is
// priced by what the copied spell does to the pick.
//
// The prompt says nothing of the spell, so targetsValue priced it as a
// plain pick: the bot's own permanent at +OwnPermanentTarget, an
// opposing creature as removed whatever the copy's damage. So a Tempt
// with Mayhem copy of Reality Shift re-picked the bot's own Atraxa once
// the opposing attackers were already taken by the other copies
// (judged-3bcf5371-1016-s2), and Grapeshot's copies went at a 5/9 and a
// 3/4 they could not kill while a 2/2 commander engine and a 2-loyalty
// Kiora were in reach (judged-92088670-2244-s1, judged-9aa44a66-1373-s0).
//
// When the copied spell on the stack declares that it harms its pick
// (removal, an exile, or damage), a pick is worth:
//
//   - the bot's own permanent, or at a team table its teammate's
//     (#10128): what losing it costs (below nothing);
//   - an opposing creature or planeswalker the copy deals damage to:
//     its removal price if the damage the stack already holds for it
//     plus the copy's, and that of the copies still to be aimed, kills
//     it, less the damage those copies could deal a player, else nothing: a third ping at a 5/9
//     it cannot kill is wasted while a 2-loyalty Kiora dies to it;
//   - an opponent the copy deals damage to: that damage at the seat
//     (giftsValue), not the flat price of a burn spell of unknown size;
//   - anything else: the ordinary price (cardTargetValue already reads
//     a permanent the stack removes as worth nothing).

// copyRetargetPrompt reports whether a pick_target chooses a new target
// for a copy of a spell.
func copyRetargetPrompt(ch *protocol.PendingChoiceView) bool {
	if ch == nil || ch.PickTarget == nil {
		return false
	}
	r := strings.ToLower(ch.Reason)
	return strings.HasPrefix(r, "choose new ") && strings.Contains(r, "for the copy")
}

// copiedSpellHarm is what the copied spell declares it does to its first
// pick: whether it harms it at all, and the damage it deals (0 for a
// removal or an exile).
func (st *state) copiedSpellHarm(ch *protocol.PendingChoiceView) (harms bool, damage int, src *protocol.CardView) {
	src = st.stack[ch.Source]
	if src == nil || src.Purpose == nil {
		return false, 0, nil
	}
	if e := entryAt(src.Purpose, 0); e != nil {
		switch {
		case e.Damage > 0 && !e.DamageIsX:
			return true, e.Damage, src
		case e.Exiles:
			return true, 0, src
		}
	}
	if src.Purpose.RemovesByExile || purposeRemoves(src.Purpose) {
		return true, 0, src
	}
	return false, 0, src
}

// copyRetargetValue prices a copy's new target. False when the prompt is
// not a copy's, or the copied spell declares no harm.
func (p *Policy) copyRetargetValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	cfg := p.cfg
	if !cfg.PriceCopyRetargets || !copyRetargetPrompt(ch) {
		return 0, false
	}
	harms, dmg, src := st.copiedSpellHarm(ch)
	if !harms {
		return 0, false
	}
	// data197: an opposing permanent whose ward the bot can't pay
	// counters the copy (#6896, ward_targets.go), so it is no pick. The
	// filter ran only after this price returned, so on 1 life a copy of
	// Incinerate went at Valgavoth's "ward—pay 2 life".
	if cfg.PriceUnpaidWard {
		targets = st.dropUnpaidWard(targets, cfg.FaceDownWard)
	}
	if v, ok := st.copiedBiterValue(cfg, ch, src, targets); ok {
		return v, true
	}
	copies := st.copiesToAim(cfg, ch)
	var v float64
	var rest []targetRef
	for _, t := range targets {
		if t.Kind == "player" && dmg > 0 && t.ID != st.me && st.evals[t.ID] != nil {
			// The copy's damage at the seat, point by point, not a
			// burn spell of unknown size.
			v += p.giftsValue(st, map[string]*giftAmounts{t.ID: {damage: dmg}}, nil)
			continue
		}
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil {
			rest = append(rest, t)
			continue
		}
		// #10128: and the teammate's (team_losses.go), whose loss is
		// the team's (CR 810.8a); before, it fell to targetsValue's flat
		// OwnPermanentTarget, a pump's plus.
		if c.Controller == st.me || p.teamLossCard(st, c) {
			v += st.opponentsChoiceValue(cfg, st.me, []targetRef{t})
			continue
		}
		if dmg <= 0 {
			rest = append(rest, t)
			continue
		}
		pending := 0
		if h, ok := st.stackHarmTo(c, cfg.PriceStackRemoval, cfg.AbilitiesOnStack); ok {
			if h.exiled || h.removed {
				continue // the stack already takes it
			}
			pending = h.damage
		}
		per := st.pickDamageFrom(st.me, src, c, dmg)
		switch {
		case cfg.CopySkipsStackKills && pending > 0 && st.stackAloneKills(src, c, pending):
			// #10234: the damage already on the stack kills it, so the
			// copy adds nothing there (and its original may lose its
			// only target, CR 608.2b).
		case isCreature(c):
			// #10289: each copy is one damage event, so the bot's own
			// amplifiers apply to each (pickDamageFrom).
			if n := copiesToKill(per, copies, func(d int) bool { return damageKills(src, c, pending+d) }); n > 0 {
				v += st.cardTargetValue(cfg, t.ID) - float64((n-1)*dmg)*cfg.DamageToOpponent
			}
		case isType(c, "planeswalker"):
			if n := copiesToKill(per, copies, func(d int) bool { return pending+d >= c.Counters["loyalty"] }); n > 0 && !protectedFrom(c, src) {
				v += st.cardTargetValue(cfg, t.ID) - float64((n-1)*dmg)*cfg.DamageToOpponent
			}
		default:
			rest = append(rest, t)
		}
	}
	return v + st.targetsValue(cfg, rest), true
}

// copiedBiterValue prices the step of a copied bite that picks the
// creature that bites (its clause is a creature "you control"): that
// creature is not harmed, so the pick is worth the damage it deals, not
// what losing it would cost, which picked the weakest biter.
func (st *state) copiedBiterValue(cfg Config, ch *protocol.PendingChoiceView, src *protocol.CardView, targets []targetRef) (float64, bool) {
	e := entryAt(src.Purpose, 0)
	if !cfg.PriceBites || e == nil || !e.Bites || !strings.Contains(strings.ToLower(ch.Reason), " you control for the copy") {
		return 0, false
	}
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if c == nil || c.Controller != st.me {
			return 0, false
		}
		v += cfg.DamageToOpponent * float64(max(c.Power, 0))
	}
	return v, true
}

// stackAloneKills reports whether pending damage, the stack's alone,
// kills creature or planeswalker c.
func (st *state) stackAloneKills(src, c *protocol.CardView, pending int) bool {
	switch {
	case isCreature(c):
		return damageKills(src, c, pending)
	case isType(c, "planeswalker"):
		return pending >= c.Counters["loyalty"]
	}
	return false
}

// copiesToKill is how many of the copies left to aim, each dealing dmg,
// it takes to kill the pick, or 0 when they do not.
func copiesToKill(dmg, copies int, dies func(damage int) bool) int {
	for n := 1; n <= copies; n++ {
		if dies(n * dmg) {
			return n
		}
	}
	return 0
}
