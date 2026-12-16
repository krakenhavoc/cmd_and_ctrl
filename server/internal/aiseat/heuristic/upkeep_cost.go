package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// upkeep_cost.go weighs the bot's own upkeep cost (#6635,
// Config.PriceOwnUpkeep): "sacrifice it unless you pay", asked in the
// bot's own upkeep by one of its own permanents. Cumulative upkeep
// (CR 702.24a, Mystic Remora) asks it with a cost that grows every turn;
// echo and the older "unless you pay" upkeeps ask it once or flat.
//
// The prompt's "yes" scored 1 against the decline's 0.5, so the bot
// paid any upkeep it could: a Remora on four age counters tapped all
// four of its lands, leaving one mana with seven cards in hand
// (judged-6a5b4daa-711-s1).
//
// The bot now asks what the mana buys this turn, as an opponent's tax
// in its upkeep is weighed (tax_before_main.go): it fills the mana it
// can make now, plus a land drop from its hand, with the casts in its
// hand, worth most first, once with the cost paid and once without. The
// decline loses the permanent, at what sacrificing it costs
// (sacrificeLoss). When paying costs the turn's casts more than that,
// it declines. Otherwise it pays, as before.

// ownUpkeepCost answers a mana "unless you pay" the bot's own permanent
// asks in the bot's own upkeep. ok is false when it has nothing to say.
func (p *Policy) ownUpkeepCost(st *state, ch *protocol.PendingChoiceView) (decline bool, why string, ok bool) {
	if !p.cfg.PriceOwnUpkeep || ch == nil || ch.Kind != choicePayUnless || ch.Chooser != st.me ||
		ch.PayCost == "" || ch.PayCards != nil || len(ch.PayEither) > 0 || ch.PayEnergy != nil || ch.PayLife != nil ||
		ch.PayDamage != nil || ch.PayNothing || ch.TapCost != nil || ch.PhyrexianSymbols > 0 || ch.AnyPlayerOffer != nil {
		return false, "", false
	}
	if !st.myTurn || st.step != "upkeep" {
		return false, "", false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return false, "", false
	}
	units := st.manaAvailable(p.manaModel(st))
	if u, ok := st.landDropUnit(); ok {
		units = append(units, u)
	}
	cost := parseManaCost(ch.PayCost, 0)
	rest, paid := payMana(append([]manaUnit(nil), units...), cost, nil)
	if !paid {
		return false, "", false
	}
	lost := st.castableHandValue(p.cfg, units) - st.castableHandValue(p.cfg, rest)
	keep := st.sacrificeLoss(p.cfg, src)
	if lost > keep {
		return true, fmt.Sprintf("upkeep: keep the mana for this turn's casts (+%.2f) over %s (−%.2f)", lost, src.Name, keep), true
	}
	return false, fmt.Sprintf("upkeep: pay it; this turn's casts lose %.2f, %s is worth %.2f", lost, src.Name, keep), true
}
