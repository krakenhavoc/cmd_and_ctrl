package heuristic

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_split.go is #7150's Config.EquipSplitsKill: before combat, an equip
// that moves an Equipment between two of the bot's own creatures is judged
// by the attack the bot's planner makes with it on each of them, when one of
// the two attacks kills a seat.
//
// equip_move.go (#2449) lets an Equipment move only onto the better body. In
// judged-8f93164a-1548-s1 Aurelia (10 power) wore four Equipment and
// Puresteel Paladin (2) none, both double strikers no blocker could stop,
// with every equip at {0} and an opponent on 6. The Paladin's 4 did not kill
// that seat, so both attacked it. One more power on the Paladin kills it
// alone, and Aurelia's 18 goes at the next seat.
//
// The attack is the planner's (plannedAttack, attack_dry_run.go), run on the
// board as it is and on the board after the move, and each is read by
// attackSplit: the seats it kills, then the damage it lands, counting at
// each seat no more than the life it has left. The move is worth the kills
// it adds at LethalBonus and that damage at DamageToOpponent, less the mana
// and the shield it moves (as haste_equip_move.go prices them).
//
// No loop: a move this rule takes makes attackSplit better, and one that
// makes it worse is refused here, whatever equip_move.go would say of the
// two bodies (it would take the Skullclamp straight back to Aurelia). An
// Equipment this rule has moved stays put for the rest of that main phase
// (p.splitMoves), since the planner need not send exactly the attack
// promised. A move that leaves the attack as good is equip_move.go's, whose
// own order settles.
//
// Left to the other rules: a turn with no kill in reach, an Equipment with a
// static row the grant reader does not know, a haste Equipment onto a
// creature that cannot attack without it (haste_equip_move.go), and a first
// equip.

// attackSplit is what an attack gets: the opponents it kills, and the damage
// it lands, at most each one's life.
type attackSplit struct {
	kills, damage int
}

// compare orders two attacks, kills first.
func (a attackSplit) compare(b attackSplit) int {
	if a.kills != b.kills {
		return a.kills - b.kills
	}
	return a.damage - b.damage
}

// equipSplit is one equip judged: ruled when equip_split.go judges it, and
// then its price before mana when it makes the attack better. addsKill is a
// seat more killed, not damage alone.
type equipSplit struct {
	ruled, better, addsKill bool
	value                   float64
}

// equipSplitValue judges an equip of src as the file comment says. ruled is
// false when the other rules keep it.
func (p *Policy) equipSplitValue(st *state, src *protocol.CardView, cp activateParams, mana int) (v float64, ruled bool) {
	host, target := p.splitPair(st, src, cp)
	if host == nil {
		return 0, false
	}
	if h := p.splitMoves; h != nil && h.seat == st.me && h.turn == st.turn && h.ids[src.InstanceID] {
		return idleEquipMove, true
	}
	key := splitKey(src, target)
	s, done := st.equipSplits[key]
	if !done {
		s = p.sharedSplit(st, src, host, target)
		if st.equipSplits == nil {
			st.equipSplits = map[string]equipSplit{}
		}
		st.equipSplits[key] = s
	}
	if !s.ruled {
		return 0, false
	}
	if !s.better {
		return idleEquipMove, true
	}
	v = s.value - float64(mana)*p.cfg.AttackTaxPenalty
	if !s.addsKill {
		// #7146: damage alone does not come before a clamp's cards
		// (clamp_draws.go; judged-4c5ab242-1357-s2).
		if cv, ok := p.clampSurvivorValue(st, src, cp, p.cfg.PassThreshold); ok {
			v = min(v, cv)
		}
	}
	return v, true
}

// splitPair is the Equipment's host and the equip's target when this rule
// may judge the equip, nil when the other rules keep it.
func (p *Policy) splitPair(st *state, src *protocol.CardView, cp activateParams) (host, target *protocol.CardView) {
	if !p.cfg.EquipSplitsKill || src == nil || src.Controller != st.me || st.view == nil || !st.myTurn ||
		st.step != "precombat_main" || len(st.stack) > 0 {
		return nil, nil
	}
	if row := rowAt(src, cp.AbilityIndex); row == nil || !row.Equip {
		return nil, nil
	}
	host, target = st.attach.hostOf(src), equipTarget(st, cp)
	if host == nil || target == nil || host.InstanceID == target.InstanceID ||
		host.Controller != st.me || target.Controller != st.me || !isCreature(host) || !isCreature(target) {
		return nil, nil
	}
	return host, target
}

func splitKey(src, target *protocol.CardView) string {
	return src.InstanceID + ">" + target.InstanceID
}

// noteSplitMove records an equip this rule priced and the bot made, so that
// Equipment is not moved again before the turn's combat.
func (p *Policy) noteSplitMove(st *state, moves []legal.Move, d aiseat.Decision) {
	if d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindActivate || len(st.equipSplits) == 0 {
		return
	}
	cp := decode[activateParams](moves[d.Index].Params)
	src, target := st.bf[cp.SourceCardID], equipTarget(st, cp)
	if src == nil || target == nil || !st.equipSplits[splitKey(src, target)].better {
		return
	}
	if row := rowAt(src, cp.AbilityIndex); row == nil || !row.Equip {
		return
	}
	if h := p.splitMoves; h == nil || h.seat != st.me || h.turn != st.turn {
		p.splitMoves = &turnEquipMoves{seat: st.me, turn: st.turn, ids: map[string]bool{}}
	}
	p.splitMoves.ids[src.InstanceID] = true
}

// judgeEquipSplit compares the planned attacks with src on host and on
// target.
func (p *Policy) judgeEquipSplit(st *state, src, host, target *protocol.CardView) equipSplit {
	g, ok := p.splitInReach(st, src, host, target)
	if !ok {
		return equipSplit{}
	}
	// #9944 (equip_dry_run_cap.go): past the decision's dry runs, the
	// other rules keep the move.
	if !p.equipRunAllowed(st, src, target) {
		return equipSplit{}
	}
	before := p.splitOf(st, *st.view, p.hasteBase(st))
	moved := st.moveGrant(src, host, target, g)
	after := p.splitOf(st, moved, p.plannedAttack(st, moved))
	if before.kills == 0 && after.kills == 0 {
		return equipSplit{}
	}
	c := after.compare(before)
	if c == 0 {
		return equipSplit{}
	}
	v := float64(after.kills-before.kills)*p.cfg.LethalBonus + float64(after.damage-before.damage)*p.cfg.DamageToOpponent
	if _, shield := equipGrants(src); shield {
		v += p.shieldMoveValue(st, host, target)
	}
	return equipSplit{ruled: true, better: c > 0, addsKill: after.kills > before.kills, value: v}
}

// splitInReach is src's grant when judgeEquipSplit asks the planner about
// moving it from host to target: target can take it and attack, and with it
// the bot's attack reaches a kill.
func (p *Policy) splitInReach(st *state, src, host, target *protocol.CardView) (protocol.PumpView, bool) {
	g, ok := splitGrant(src)
	if !ok || target.SummoningSick || target.Toughness+g.Toughness <= target.DamageMarked ||
		(!couldAttack(host) && !couldAttack(target)) {
		return g, false
	}
	for _, o := range st.opps {
		if !o.Eliminated && o.Life > 0 && !o.CantLoseLife && !o.NoDamage &&
			p.teamDamage(st, o, nil, map[string]*protocol.PumpView{target.InstanceID: &g}, nil, nil, nil, false, nil, p.spareMana(st)) >= o.Life {
			return g, true
		}
	}
	return g, false
}

// splitOf reads attack sent, declared from view.
func (p *Policy) splitOf(st *state, view protocol.GameView, sent map[string]string) attackSplit {
	var out attackSplit
	me, err := uuid.Parse(st.me)
	if err != nil || len(sent) == 0 {
		return out
	}
	view.Turn.Step = "declare_attackers"
	view.Battlefield.Cards = slices.Clone(view.Battlefield.Cards)
	for i := range view.Battlefield.Cards {
		c := &view.Battlefield.Cards[i]
		c.AttackingTarget = sent[c.InstanceID]
	}
	q := &Policy{cfg: p.cfg}
	qs := q.newState(aiseat.Input{View: view, Seat: me})
	for _, o := range qs.opps {
		attackers := committedAttackers(qs, o)
		if len(attackers) == 0 || o.Eliminated || o.Life <= 0 || o.CantLoseLife || o.NoDamage {
			continue
		}
		hit := lethalCombat(qs, o.ID, attackers, defenderBlockers(qs, o.ID))
		out.damage += min(hit, o.Life)
		if hit >= o.Life {
			out.kills++
		}
	}
	return out
}

// moveGrant is the view with src and its grant g on target, not on host. It
// never overstates the bot's attack: host loses each keyword of g unless
// another attachment of its own grants it, though it may have the keyword
// itself, and a host that entered this turn is summoning sick again without
// haste.
func (st *state) moveGrant(src, host, target *protocol.CardView, g protocol.PumpView) protocol.GameView {
	kept := map[string]bool{}
	for _, b := range st.bfCards() {
		if h := st.attach.hostOf(b); b.InstanceID == src.InstanceID || h == nil || h.InstanceID != host.InstanceID {
			continue
		}
		if o, ok := splitGrant(b); ok {
			for _, kw := range o.Keywords {
				kept[kw] = true
			}
		}
	}
	view := *st.view
	view.Battlefield.Cards = slices.Clone(st.view.Battlefield.Cards)
	for i := range view.Battlefield.Cards {
		c := &view.Battlefield.Cards[i]
		switch c.InstanceID {
		case src.InstanceID:
			to := *c.AttachedTo
			to.ID = target.InstanceID
			c.AttachedTo = &to
		case target.InstanceID:
			*c = *pumped(c, []*protocol.PurposeView{{Pump: &g}})
		case host.InstanceID:
			c.Power -= g.Power
			c.Toughness -= g.Toughness
			c.Abilities = slices.DeleteFunc(slices.Clone(c.Abilities), func(kw string) bool {
				return slices.Contains(g.Keywords, kw) && !kept[kw]
			})
			if st.enteredThisTurn(c.InstanceID) && !hasKeyword(c, "haste") {
				c.SummoningSick = true
			}
		}
	}
	return view
}

// splitGrant is the power, toughness and keywords src gives its creature,
// false when it has a static row that says anything else: protection and
// "can't be blocked" are in the view in more than one place, so an Equipment
// with either is left alone.
func splitGrant(src *protocol.CardView) (protocol.PumpView, bool) {
	for i := range src.AbilityRows {
		if r := &src.AbilityRows[i]; r.Kind == "static" && !attachRowReads(r.Label) {
			return protocol.PumpView{}, false
		}
	}
	g, ok := readAttachRows(src)
	return g.pump, ok && !g.pump.CantBeBlocked && len(g.protection) == 0
}
