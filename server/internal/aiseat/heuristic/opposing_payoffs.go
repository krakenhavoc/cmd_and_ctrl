package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// opposing_payoffs.go is Config.PriceOpposingPayoffs (#7211): an
// opposing payoff engine priced, as a removal target, with what it pays.
//
// PriceOpposingYield (opposing_yield.go) prices the triggered rows that
// declare how often they fire (ADR 0241's `fires`). A creature-enter
// payoff (Purphoros, God of the Forge, Impact Tremors, Witty Roastmaster)
// and a cast payoff (Guttersnipe, Y'shtola, Firebrand Archer) declare
// what one firing pays, in their own purpose fields, and no `fires`, so
// an opponent's was priced as its body. In judged-f50eed11-668-s1 that
// put Purphoros at 2.80, a 4-mana enchantment, under Brimstone Vandal's
// 2/3 at 3.42, and Bronzebeak Foragers exiled the Vandal.
//
// With the switch on, such a row adds what one firing pays its
// controller (landfallRowValue, the units engine_yield.go's firingValue
// uses: DamageToOpponent for each point at each of its opponents) times
// the firings over engineTurns: engineCreatureCastsPerTurn a turn for a
// creature-enter payoff, as opposing_yield.go counts a `creature_enters`
// row, and engineCastsPerTurn for a cast payoff. opposingYield weighs it
// by opposingYieldShare with the rest. Nobody's hand is read.

// engineCastsPerTurn is how many spells of the kind a cast payoff pays
// on its controller is expected to cast each turn.
const engineCastsPerTurn = 1

// opposingPayoffYield is what an opposing permanent's payoff row pp, one
// that declares no `fires`, yields its controller over engineTurns,
// before opposingYieldShare. Zero with the switch off and for any other
// row.
func (st *state) opposingPayoffYield(cfg Config, pp *protocol.PurposeView) float64 {
	if !cfg.PriceOpposingPayoffs || pp == nil {
		return 0
	}
	switch {
	case untypedEnterPayoff(pp) != nil:
		l := protocol.LandfallPayoffView(*pp.CreatureEnterPayoff)
		return max(st.landfallRowValue(cfg, &l), 0) * float64(engineCreatureCastsPerTurn*engineTurns)
	case pp.CastPayoff != nil:
		l := protocol.LandfallPayoffView{DamageEachOpponent: pp.CastPayoff.DamageEachOpponent + pp.CastPayoff.LoseLifeEachOpponent}
		return max(st.landfallRowValue(cfg, &l), 0) * float64(engineCastsPerTurn*engineTurns)
	}
	return 0
}
