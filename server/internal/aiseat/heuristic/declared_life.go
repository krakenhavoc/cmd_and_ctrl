package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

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
	if !p.purposePriced(ps) {
		return 0
	}
	life := st.myEval.Life
	left := max(life-p.attackReach(st), m.Cost.Life)
	return st.w.LifeCostValue(life, m.Cost.Life) - st.w.LifeCostValue(left, m.Cost.Life) - p.cfg.LifePayoff*float64(paid)
}

// attackReach is the most combat damage one opponent's creatures deal the
// bot in an attack, as lethalAttackReach counts it.
func (p *Policy) attackReach(st *state) int {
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
		if st.myEval.CreatureCount > 0 {
			reach = s.EvasivePower + (s.Power-s.EvasivePower)/2
		}
		most = max(most, reach)
	}
	return most
}
