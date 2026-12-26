package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// declared_life.go is #7117's Config.DeclaredRowsPayLife: the life an
// activated row costs is only a cost when the row says what it buys.
//
// costValue adds LifePayoff (0.35 a point) for the life a move pays,
// standing in for a payoff the bot cannot read: Griselbrand's seven life
// is a good deal at 40. valueOf added it to a declared payoff as well, so
// Staff of Compleation's "{T}, Pay 4 life: Draw a card" was worth 1.20
// for the card, 1.40 for the life and −0.48 for its price: +2.12 at any
// life total above DangerLife, whatever was about to attack. Two seats
// paid 8 life for two cards and died in a turn those 8 points outlast
// (54503 A, 54508 A).
//
// With the switch on a row whose own purpose is priced (purposePriced)
// keeps its payoff and is charged the life alone, at the life the
// opposing board leaves: the total it falls to after the strongest
// opponent's attack, half of its non-evasive power blocked when the bot
// has creatures (lethalAttackReach's reading). The price is quadratic
// under DangerLife, so four life at 24 facing 30 power is dear and at 37
// facing nothing is not.
//
// #7187's Config.RiderRowsPayLife: a row whose only declared payoff is a
// rider (riders.go) is declared too. Its price is ActivateBase plus what
// the rider is worth on this board, and the life it pays is a cost:
// Staff of Compleation's "{T}, Pay 3 life: Proliferate." with no counter
// on the table proliferated nothing for 3 life at +1.19, every point of it
// the proxy (54404 B, turns 3 and 4). Such a row is worth its rider alone:
// the flat ActivateBase stands in for an effect the bot cannot read, and
// this one it can. A row that picks through a Harmful clause is declared
// as well, since its pick is priced at what it destroys: the Staff's
// "Pay 1 life: Destroy target permanent you own." at its own Forest.

// declaredRowLife re-prices the life part of activation m's cost: what to
// add to the cost costValue priced. Zero for a move the switch does not
// cover.
func (p *Policy) declaredRowLife(st *state, m legal.Move) float64 {
	if !p.cfg.DeclaredRowsPayLife || m.Kind != legal.KindActivate || m.Cost == nil || st.myEval == nil {
		return 0
	}
	paid := m.Cost.Life - m.Cost.PhyrexianLife - m.Cost.TargetTaxLife
	if paid <= 0 {
		return 0
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	if src == nil || src.Controller != st.me || untapLandsMove(st, m) {
		return 0
	}
	var ps purposeSet
	ps.add(rowPurpose(src, ap.AbilityIndex))
	if p.fetchCountsItsLand(st, src, rowAt(src, ap.AbilityIndex), ps) && !p.lifeEntersReach(st, m.Cost.Life) {
		// #8239 (fetch_own_land.go): a fetch's point buys a land that
		// taps for the rest of the game, at the life it is paid at. The
		// land is its payoff, so the proxy goes as for any declared row.
		return -p.cfg.LifePayoff * float64(paid)
	}
	var flat float64
	if !p.purposePriced(ps) {
		switch {
		case p.riderRowPaysLife(ps):
			// #7187: the rider is what the life buys, so the row is
			// worth the rider alone, not the flat price beside it.
			flat = p.cfg.ActivateBase
		case p.harmfulRowPaysLife(src, ap):
		case p.tokenRowPaysLife(rowAt(src, ap.AbilityIndex)):
			// #7656 (token_row_life.go).
		default:
			return 0
		}
	}
	life := st.myEval.Life
	left := max(life-p.attackReach(st), m.Cost.Life)
	return st.w.LifeCostValue(life, m.Cost.Life) - st.w.LifeCostValue(left, m.Cost.Life) - p.cfg.LifePayoff*float64(paid) - flat
}

// attackReach is the most combat damage one opponent's creatures deal the
// bot in an attack, as lethalAttackReach counts it.
func (p *Policy) attackReach(st *state) int {
	if st.myEval == nil {
		return 0
	}
	return p.attackReachWith(st, st.myEval.CreatureCount > 0)
}

// attackReachWith is attackReach with half of the non-evasive power
// blocked when blocks is true.
func (p *Policy) attackReachWith(st *state, blocks bool) int {
	if st.myEval == nil || st.myEval.CantLoseLife {
		return 0
	}
	t := st.table()
	most := 0
	for _, o := range st.opps {
		s := t.Of(o.ID)
		if s == nil {
			continue
		}
		reach := s.Power
		if blocks {
			reach = s.EvasivePower + (s.Power-s.EvasivePower)/2
		}
		most = max(most, reach)
	}
	// #8217 (damage_doubler.go): a Sawhorn Nemesis that chose the bot.
	return most * st.damageToMeFactor()
}

// riderRowPaysLife reports whether a row that prices nothing else declares
// a rider, so its life is charged (#7187, Config.RiderRowsPayLife).
func (p *Policy) riderRowPaysLife(ps purposeSet) bool {
	return p.cfg.RiderRowsPayLife && p.cfg.PriceRiders && ps.riders.any()
}

// harmfulRowPaysLife reports whether the activation picks through a
// Harmful clause (harmful_target.go), which prices what the pick loses, so
// its life is charged too (#7187, Config.RiderRowsPayLife): Staff of
// Compleation's "{T}, Pay 1 life: Destroy target permanent you own."
func (p *Policy) harmfulRowPaysLife(src *protocol.CardView, ap activateParams) bool {
	if !p.cfg.RiderRowsPayLife {
		return false
	}
	for _, t := range ap.Targets {
		if t.Kind == "card" && rowHarmful(src, ap.AbilityIndex, t) {
			return true
		}
	}
	return false
}
