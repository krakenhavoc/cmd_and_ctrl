package heuristic

// plan_refused.go is Config.PlanDropsRefusedCasts (#10362): a cast the
// bot's own pricing refuses is no member of the turn plan (ADR 0136).
//
// A cast priced at or below suicideValue is one the bot must not make:
// an opponent's cast punisher takes its last life for it
// (cast_punisher.go), its search empties the library, and so on. The
// plan summed its members' prices, so the refusal stood only while
// nothing lifted it, and PlanRockFundsSet (plan_rock_funds.go, #7484)
// does: a mana rock below fundingRockPrice that pays for a pair's other
// cast counts at fundingRockPrice. In bot388's rebuild of judged159's
// window (judged-arsonist-last-life-s3) golgari-reanimator on 1 life,
// under an opponent's untapped Gleeful Arsonist, priced Fellwar Stone
// at −1000 and still cast it first, "plan: Fellwar Stone → Sheoldred,
// Whispering One (+13.81)": the Arsonist's trigger kills the caster
// before the Stone resolves. With the switch such a cast is left out of
// the candidates, so no lift and no set can bring it back.

// planRefused reports whether a cast priced v is refused, and so no plan
// member (Config.PlanDropsRefusedCasts).
func (p *Policy) planRefused(v float64) bool {
	return p.cfg.PlanDropsRefusedCasts && v <= suicideValue
}
