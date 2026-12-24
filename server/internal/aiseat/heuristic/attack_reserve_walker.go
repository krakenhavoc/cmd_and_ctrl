package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_reserve_walker.go is Config.ReserveYieldsToWalkerKill (#7284,
// #3615 judged32): the attack reserve does not hold back a creature that
// certainly kills an opponent's planeswalker.
//
// In judged32's `judged-b48f7045-1194-s2` (lcc-ahoy-mateys, seed 610706)
// the bot was at 11 life with one creature, Malcolm, Keen-Eyed Navigator
// (2/2 flying). Elspeth, Sun's Champion was on 1 loyalty and every
// creature her controller had was tapped. The attack is worth +2.69 with
// Malcolm's keepValue (#6608) already charged, but Malcolm was the
// reserve, so walkerAttack skipped it before reading that price.
//
// This is not a general yield of the reserve to the priced crack-back.
// That is an open owner decision on #7284, and a general switch sent
// Kynaios and Tiro, the only blocker at 8 life, at Lord Windgrace
// (`judged-61af93ae-1230-s3`). The reserve gives way only when:
//
//   - the attacker alone deals the planeswalker its whole loyalty;
//   - its controller has nothing untapped that could block the attacker,
//     Vehicles it might crew included;
//   - without the attacker at home, no opponent could kill the bot alone
//     even with a swing half again as big as its board shows, or with
//     half again the poison. The margin is for what the board does not
//     show: a pump, a haste creature, a Vehicle.
//
// The attack still pays its keepValue, tax and the rest in walkerAttack,
// and still has to beat passing.

// reserveYieldsToWalkerKill reports whether atk, which the reserve would
// keep home, may attack planeswalker w. home is the bot's blockers with
// atk among them.
func (p *Policy) reserveYieldsToWalkerKill(st *state, atk, w *protocol.CardView, home []*protocol.CardView) bool {
	if !p.cfg.ReserveYieldsToWalkerKill || !p.cfg.AttackKeepsBlockers || st.myEval == nil || st.seat == nil {
		return false
	}
	loyalty := w.Counters["loyalty"]
	if loyalty <= 0 || combatPower(atk) < loyalty || protectedFrom(w, atk) {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == w.Controller && !c.Tapped && (isCreature(c) || typeLineWord(c.TypeLine, "vehicle")) &&
			couldBlock(st, w.Controller, atk, c) {
			return false
		}
	}
	var without []*protocol.CardView
	for _, c := range home {
		if c.InstanceID != atk.InstanceID {
			without = append(without, c)
		}
	}
	// A swing half again as big kills exactly when the swing itself takes
	// two thirds of the life, or of the poison left.
	twoThirds := func(n int) int { return (2*n + 2) / 3 }
	thin := *st
	eval, seat := *st.myEval, *st.seat
	eval.Life = twoThirds(eval.Life)
	seat.Poison = poisonLethal - twoThirds(poisonLethal-seat.Poison)
	thin.myEval, thin.seat = &eval, &seat
	_, killers := p.crackBackThreat(&thin, without)
	return killers == 0
}
