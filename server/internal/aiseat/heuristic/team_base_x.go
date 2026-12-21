package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// team_base_x.go is #6693's Config.PriceTeamBaseX: Mirror Entity's "{X}:
// Until end of turn, creatures you control have base power and toughness
// X/X", declared as Purpose.TeamBaseX.
//
// The row declared only the `pump` answer, so it was priced by the {X}
// proxy (ActivateBase + SpellPerMana × X) as a mana sink: activated in
// the first main phase and the draw step, before any blocker was
// declared, and once for X=1 on a team already at 9/9 from an earlier
// activation, which made Baneslayer Angel and the rest 1/1s for the
// attack (the later effect wins, CR 613.7).
//
// The change lasts until end of turn and does nothing on its own, so it
// is priced by the combat it changes, the way pump_timing.go prices a
// team pump after blocks:
//
//   - in the declare blockers step, each of the bot's creatures in combat
//     becomes X/X: an attacker's damage through, the blockers it now
//     kills or no longer kills, and its own death or survival; a blocker's
//     kill of its attacker and its own survival; LethalBonus when the
//     damage through now reaches a defender's life. A creature bigger
//     than X shrinks, and that is priced as a loss;
//   - in the bot's declare attackers step with no attacker some untapped
//     creature of its defender could block, the same, as no block will
//     come;
//   - anywhere else it is worth nothing yet: before blocks the defender
//     would block around it, and outside combat it changes nothing.
//
// #6665: Jolrael, Mwonvuli Recluse's "{4}{G}{G}: ... base power and
// toughness X/X, where X is the number of cards in your hand" declares
// the same TeamBaseX with TeamBaseXHand, and under
// Config.PriceTeamBaseXHand is priced the same way with X the cards in
// the bot's hand. It was priced at the flat ActivateBase less its six
// mana, 0.20 at best, and used in 0 of 52 windows in #3615's judged13.
// Off, the row keeps that price.
//
// X/X is read as the creature's power and toughness: an anthem or a
// counter on top of the base is not counted, so the price is a floor for
// a team that has them. X=0 kills every creature the bot controls.

// teamBaseXValue is the price of a TeamBaseX row at x, or false when the
// row declares none.
func (p *Policy) teamBaseXValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, x int) (float64, bool) {
	if !p.cfg.PriceTeamBaseX || src == nil || row == nil || row.Purpose == nil || !row.Purpose.TeamBaseX || src.Controller != st.me {
		return 0, false
	}
	if row.Purpose.TeamBaseXHand {
		// #6665: Jolrael's X is the cards in the bot's hand as the row
		// resolves; the activation itself moves no card.
		if !p.cfg.PriceTeamBaseXHand {
			return 0, false
		}
		x = len(st.seat.Hand.Cards)
	}
	if x <= 0 {
		v := 0.0
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller == st.me && isCreature(c) {
				v -= st.permanentValue(c)
			}
		}
		return v, true
	}
	switch {
	case st.step == "declare_blockers":
	case st.myTurn && st.step == "declare_attackers" && !st.attackersBlockable():
	default:
		return 0, true
	}
	v := 0.0
	before, after := map[string]int{}, map[string]int{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) || !inCombatNow(st, c) {
			continue
		}
		up := *c
		up.Power, up.Toughness = x, x
		if c.AttackingTarget != "" {
			blockers := blockersOn(st, c.InstanceID)
			was, now := connects(c, blockers), connects(&up, blockers)
			before[c.AttackingTarget] += was
			after[c.AttackingTarget] += now
			v += float64(now-was) * p.cfg.DamageToOpponent
			wasKilled, nowKilled := map[string]bool{}, map[string]bool{}
			for _, b := range orderedKills(c, blockers) {
				wasKilled[b.InstanceID] = true
			}
			for _, b := range orderedKills(&up, blockers) {
				nowKilled[b.InstanceID] = true
			}
			for _, b := range blockers {
				switch {
				case nowKilled[b.InstanceID] && !wasKilled[b.InstanceID]:
					v += st.permanentValue(b)
				case wasKilled[b.InstanceID] && !nowKilled[b.InstanceID]:
					v -= st.permanentValue(b)
				}
			}
			switch dies, nowDies := gangKills(c, blockers), gangKills(&up, blockers); {
			case dies && !nowDies:
				v += st.permanentValue(c)
			case !dies && nowDies:
				v -= st.permanentValue(c)
			}
			continue
		}
		if a := st.bf[c.BlockingTarget]; a != nil {
			switch k, nowK := kills(c, a), kills(&up, a); {
			case nowK && !k:
				v += st.permanentValue(a)
			case k && !nowK:
				v -= st.permanentValue(a)
			}
			switch d, nowD := kills(a, c), kills(a, &up); {
			case d && !nowD:
				v += st.permanentValue(c)
			case !d && nowD:
				v -= st.permanentValue(c)
			}
		}
	}
	for def, n := range after {
		if e := st.evals[def]; e != nil && !e.CantLoseLife && before[def] < e.Life && n >= e.Life {
			v += p.cfg.LethalBonus
			break
		}
	}
	// CombatGrant rides on a change that helps in this combat, as on a
	// team pump after blocks.
	if v > 0 {
		v += p.cfg.CombatGrant
	}
	return v, true
}
