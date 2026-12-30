package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activation_kill.go is Config.ActivationKills (#6610): an activation on
// offer whose declared damage or life loss takes an opponent's last life
// is taken before anything else the window offers.
//
// dsc seed 9200102, turn 44: the last opponent was on 4, and Ishkanah,
// Grafwidow's "{6}{B}: Target opponent loses 1 life for each Spider you
// control" counted exactly 4. In upkeep the drain was priced +12.98 and
// the bot turned up Moldgraf Monstrosity; in the main phase it cast Beast
// Whisperer on its turn plan. pingFinish (pinger.go) reads only free rows,
// and the counted loss (counted_life_loss.go) was read only by the
// ordinary price, which a plan or another rule can outrank. A row whose
// cost is mana is offered only when the bot can pay it, so the move on
// offer is the kill.
//
// With Config.RepeatedActivationKills the same row counts as many times
// as the bot's open mana pays it again (repeatTimes), plus the copies of
// it already on the stack at that seat, when the row costs only mana and
// nothing bounds it to once: Ishkanah's {6}{B} twice from fourteen lands
// drains 2 x 4 at a seat on 8. The first activation is the move; the
// next window counts the one on the stack and asks again.
//
// With Config.PingKills too, in the bot's own declare blockers step the
// damage its unblocked attackers will deal each seat is counted with the
// activation (eng15), as pingFinish does for free pings: a mana-cost
// ping that is short alone is the kill beside the attack. A row that
// removes counters from its own source leaves that source out of the
// attack, since it shrinks as it pings.

// activationKill is the activation on offer, aimed at one opponent, whose
// declared damage or life loss is at least that opponent's life: the
// seat closest to dead first.
func (p *Policy) activationKill(st *state, moves []legal.Move) (aiseat.Decision, bool) {
	if !p.cfg.ActivationKills || st.view == nil {
		return aiseat.Decision{}, false
	}
	best, bestLife, bestAmt, bestCombat := -1, 0, 0, 0
	var bestID, bestSrc string
	blocked := p.cfg.PingKills && st.myTurn && st.step == "declare_blockers"
	for i := range moves {
		m := moves[i]
		if m.Kind != legal.KindActivate {
			continue
		}
		cp := decode[activateParams](m.Params)
		if len(cp.Targets) != 1 || cp.Targets[0].Kind != "player" {
			continue
		}
		src := st.bf[cp.SourceCardID]
		if src == nil || src.Controller != st.me || src.Unimplemented {
			continue
		}
		row := activatedRow(src, cp.AbilityIndex)
		if row == nil || row.SacrificeSelf || (row.LifeCost > 0 && row.LifeCost >= st.myLife()) {
			continue
		}
		e := p.countedLossEntry(st, entryAtX(rowEntryFor(src, cp.AbilityIndex, cp.Targets[0]), cp.XValue, false))
		if e == nil {
			continue
		}
		one := e.LifeLoss
		if !hasKeyword(src, "infect") {
			one += e.Damage
		}
		if one <= 0 {
			continue
		}
		for _, o := range st.opps {
			if o.ID != cp.Targets[0].ID || o.Eliminated || o.Life <= 0 || o.CantLoseLife || o.Teammate {
				continue
			}
			// eng15: after blocks, what the unblocked attackers will deal
			// o comes off the life the activation must take.
			need, combat := o.Life, 0
			if blocked {
				var spent map[string]bool
				if row.CounterCostN > 0 && row.CounterCostSelf {
					spent = map[string]bool{src.InstanceID: true}
				}
				combat = unblockedAttackDamage(st, o, spent)
				if combat >= need {
					// The attack kills by itself; the activation adds nothing.
					continue
				}
				need -= combat
			}
			// data180: the copies already on the stack resolve first. When
			// they take the seat's last life, one more is wasted: seed
			// 18010209 drained a seat on 7 twice with seven Spiders.
			onStack := st.ownCopiesOnStack(src, row, o.ID)
			if one*onStack >= need {
				continue
			}
			amt := one
			if amt < need && p.cfg.RepeatedActivationKills && cp.XValue == 0 {
				amt = one * (p.repeatTimes(st, m, row) + onStack)
			}
			if amt >= need && (best < 0 || o.Life < bestLife) {
				best, bestLife, bestAmt, bestCombat, bestID, bestSrc = i, o.Life, amt, combat, o.ID, src.Name
			}
		}
	}
	if best < 0 {
		return aiseat.Decision{}, false
	}
	reason := fmt.Sprintf("activation kill: %s's %d for %s's last %d", bestSrc, bestAmt, st.seatName(bestID), bestLife)
	if bestCombat > 0 {
		reason += fmt.Sprintf(", with %d from the unblocked attack", bestCombat)
	}
	return aiseat.Decision{Index: best, Reason: reason}, true
}

// repeatTimes is how many times activation m of row can be paid
// from the bot's open mana in a row, this activation included: zero for
// a row that costs anything but mana, taps its source, has an X, says
// "only once", or cannot be paid now. Each activation is paid from what
// the last one left.
func (p *Policy) repeatTimes(st *state, m legal.Move, row *protocol.ActivatedAbilityView) int {
	if row.ManaCost == "" || row.TapCost || row.LifeCost != 0 || row.EnergyCost != 0 || row.EnergyCostX ||
		row.LoyaltyCost != nil || row.SacrificeLabel != "" || row.MillCost != 0 || row.Exhausted || row.OnceUsed ||
		row.CounterCostN > 0 || row.CounterCostAmong || row.CounterCostVariable || row.CounterCostAdd != 0 ||
		strings.Contains(strings.ToLower(row.Label), "only once") || !p.costsOnlyManaAndTaps(st, m) {
		return 0
	}
	cost := row.ManaCost
	if row.ChargedManaCost != nil {
		cost = *row.ChargedManaCost
	}
	if strings.ContainsAny(cost, "XYZ") {
		return 0
	}
	mc := parseManaCost(cost, 0)
	units := st.manaAvailable(p.manaModel(st))
	n := 0
	for ; n < 20; n++ {
		left, ok := payMana(units, mc, nil)
		if !ok {
			break
		}
		units = left
	}
	return n
}

// ownCopiesOnStack is how many activations of src's row the bot already
// has on the stack aimed at seat: they resolve before anything it adds.
func (st *state) ownCopiesOnStack(src *protocol.CardView, row *protocol.ActivatedAbilityView, seat string) int {
	n := 0
	for i := range st.view.StackItems {
		s := &st.view.StackItems[i]
		if s.Kind != "activated" || s.Controller != st.me || s.SourceCardID != src.InstanceID || s.Label != row.Label {
			continue
		}
		for _, t := range s.Targets {
			if t.ID == seat {
				n++
				break
			}
		}
	}
	return n
}
