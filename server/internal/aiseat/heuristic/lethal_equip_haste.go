package heuristic

import (
	"cmp"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lethal_equip_haste.go is Config.KillEquipsHaste (#7736): the kill
// search (lethal_search.go) gives haste from an Equipment.
//
// judged-bbcc57bb-1742-s3: on 7 lands, with heuristic00 tapped out on 9,
// the bot cast Bite Down. Kami of Whispered Hopes (3) and Swiftfoot Boots
// (2, equip 1) were in hand: Kami enters with Grumgully's counter, then
// Tribute to the World Tree puts two more on it and Kami's own static a
// third, so the hasted 5/5 and Grumgully's 4 are exactly 9. The search
// had no piece for it: a line was casts only, so an equip was never
// tried, and a creature joined the attack only with haste of its own and
// at its printed size.
//
// With the switch on, in the bot's precombat main phase:
//
//   - A haste Equipment in hand (grantsHaste, and its equip cost known:
//     Purpose.EquipCost, projected from the card's equip ability) is a
//     piece that costs its cast and one equip together, and hastes one
//     creature the line casts or one of the bot's that cannot attack yet,
//     the biggest.
//   - An equip on offer of a haste Equipment already on the battlefield
//     onto such a creature of the bot's is a piece too, for the window
//     after the Equipment resolves.
//   - A creature cast without haste is a piece whose body joins only when
//     a piece of the line hastes it.
//   - A creature the line casts, hasted or with haste of its own, joins
//     at the size its entry counters make it (enteringBody).
//
// A creature that can already attack gains nothing from a haste, so no
// equip onto one is a piece, and an Equipment without haste is none.

// enteringBody is c as it would enter under the bot's control this turn:
// untapped, able to attack only with haste, and grown by the +1/+1
// counters its entry gets. Those are the bot's battlefield's
// creature_entry_counters (Grumgully, Rhythm of the Wild) and c's own
// fixed entry counters, then each creature_enters row's entering_counters
// (Tribute to the World Tree, unless c's power by then draws instead),
// every placement made bigger by the extra_plus_one_counters of the bot's
// battlefield (Kami, Hardened Scales) and, once c is on the battlefield,
// by c's own. Doublers are left out, so the size is never more than the
// board makes it.
func (st *state) enteringBody(c *protocol.CardView, grow bool) *protocol.CardView {
	out := *c
	out.Controller = st.me
	out.Tapped, out.AttackingTarget = false, ""
	out.SummoningSick = !hasKeyword(c, "haste")
	if !grow || !isCreature(c) {
		return &out
	}
	entry, extra := 0, 0
	var rows []*protocol.PurposeView
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if b.Controller != st.me {
			continue
		}
		if b.Purpose != nil {
			entry += b.Purpose.CreatureEntryCounters
			extra += b.Purpose.ExtraPlusOneCounters
		}
		for j := range b.AbilityRows {
			r := &b.AbilityRows[j]
			if pp := r.Purpose; r.Kind == "triggered" && pp != nil && pp.Fires == "creature_enters" && pp.EnteringCounters > 0 {
				rows = append(rows, pp)
			}
		}
	}
	self := 0
	if c.Purpose != nil {
		self = c.Purpose.ExtraPlusOneCounters
		if ec := c.Purpose.EntryCounters; ec != nil {
			for _, e := range *ec {
				if e.Kind == "+1/+1" && !e.AmountIsX {
					entry += e.Amount
				}
			}
		}
	}
	n := 0
	if entry > 0 {
		n = entry + extra
	}
	for _, pp := range rows {
		if pp.DrawsAtPower > 0 && c.Power+n >= pp.DrawsAtPower {
			continue
		}
		n += pp.EnteringCounters + extra + self
	}
	out.Power += n
	out.Toughness += n
	return &out
}

// equipHasteCost is the mana a haste Equipment in hand costs to cast and
// equip once, and whether the search can price it.
func equipHasteCost(card *protocol.CardView, cast manaCost) (manaCost, bool) {
	if !isType(card, "equipment") || !grantsHaste(card) || card.Purpose == nil || card.Purpose.EquipCost == "" {
		return cast, false
	}
	eq := parseManaCost(card.Purpose.EquipCost, 0)
	cast.generic += eq.generic
	cast.colored = append(slices.Clip(cast.colored), eq.colored...)
	return cast, true
}

// equipHastePieces is the equips on offer of the bot's haste Equipment
// onto a creature of its own that cannot attack yet, one piece each.
func (p *Policy) equipHastePieces(st *state, moves []legal.Move) map[string][]*killPiece {
	out := map[string][]*killPiece{}
	for i := range moves {
		m := moves[i]
		if m.Kind != legal.KindActivate {
			continue
		}
		cp := decode[activateParams](m.Params)
		src := st.bf[cp.SourceCardID]
		if src == nil || src.Controller != st.me || !grantsHaste(src) {
			continue
		}
		if row := rowAt(src, cp.AbilityIndex); row == nil || !row.Equip {
			continue
		}
		if c := m.Cost; c != nil && (c.Life > 0 || len(c.Counters) > 0 || c.Hand > 0) {
			continue
		}
		var host *protocol.CardView
		for _, t := range cp.Targets {
			if t.Kind != "player" {
				host = st.bf[t.ID]
			}
		}
		if host == nil || host.Controller != st.me || !isCreature(host) || host.Tapped || !sickToAttack(host) ||
			hasKeyword(host, "defender") || hasRestriction(host, "cant_attack") || host.Power <= 0 {
			continue
		}
		cost := manaCost{}
		if m.Cost != nil && m.Cost.Mana != "" {
			cost = parseManaCost(m.Cost.Mana, 0)
		}
		k := &killPiece{index: i, move: m, card: src, cost: cost, rank: 3, hastes: 1, hasteHost: host.InstanceID}
		if p.cfg.KillEquipMoveUnhastes {
			k.hasteLeaves = st.equipLeavesSick(src, host)
		}
		out["equip:"+src.InstanceID] = append(out["equip:"+src.InstanceID], k)
	}
	return out
}

// hastedBodies is the creatures a line's hastes let attack: each equip
// onto a named host first, then each Equipment cast from hand onto the
// biggest creature left that cannot attack yet, the line's own or the
// bot's.
func (st *state) hastedBodies(line []*killPiece) []*protocol.CardView {
	free := 0
	var named []string
	var cands []*protocol.CardView
	for _, k := range line {
		switch {
		case k.hasteHost != "":
			named = append(named, k.hasteHost)
		case k.hastes > 0:
			free += k.hastes
		}
		if k.sick != nil {
			cands = append(cands, k.sick)
		}
	}
	if free == 0 && len(named) == 0 {
		return nil
	}
	var out []*protocol.CardView
	used := map[string]bool{}
	for _, id := range named {
		if c := st.bf[id]; c != nil && !used[id] {
			used[id] = true
			h := *c
			h.SummoningSick = false
			out = append(out, &h)
		}
	}
	if free == 0 {
		return out
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) && !c.Tapped && sickToAttack(c) && c.AttackingTarget == "" &&
			!hasKeyword(c, "defender") && !hasRestriction(c, "cant_attack") && !used[c.InstanceID] {
			cands = append(cands, c)
		}
	}
	slices.SortStableFunc(cands, func(a, b *protocol.CardView) int { return cmp.Compare(combatPower(b), combatPower(a)) })
	for _, c := range cands {
		if free == 0 {
			break
		}
		if used[c.InstanceID] || combatPower(c) <= 0 {
			continue
		}
		used[c.InstanceID] = true
		free--
		h := *c
		h.SummoningSick = false
		out = append(out, &h)
	}
	return out
}

// handHasteEquipment reports whether the bot has a haste Equipment it can
// price in hand or on the battlefield, so that a creature cast without
// haste is worth a piece.
func (st *state) handHasteEquipment() bool {
	if st.seat != nil {
		for i := range st.seat.Hand.Cards {
			if c := &st.seat.Hand.Cards[i]; isType(c, "equipment") && grantsHaste(c) && c.Purpose != nil && c.Purpose.EquipCost != "" {
				return true
			}
		}
	}
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me && isType(c, "equipment") && grantsHaste(c) {
			return true
		}
	}
	return false
}
