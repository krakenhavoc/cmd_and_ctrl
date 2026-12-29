package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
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

// activationKill is the activation on offer, aimed at one opponent, whose
// declared damage or life loss is at least that opponent's life: the
// seat closest to dead first.
func (p *Policy) activationKill(st *state, moves []legal.Move) (aiseat.Decision, bool) {
	if !p.cfg.ActivationKills || st.view == nil {
		return aiseat.Decision{}, false
	}
	best, bestLife, bestAmt := -1, 0, 0
	var bestID, bestSrc string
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
		amt := e.LifeLoss
		if !hasKeyword(src, "infect") {
			amt += e.Damage
		}
		if amt <= 0 {
			continue
		}
		for _, o := range st.opps {
			if o.ID != cp.Targets[0].ID || o.Eliminated || o.Life <= 0 || o.CantLoseLife || o.Teammate {
				continue
			}
			if amt >= o.Life && (best < 0 || o.Life < bestLife) {
				best, bestLife, bestAmt, bestID, bestSrc = i, o.Life, amt, o.ID, src.Name
			}
		}
	}
	if best < 0 {
		return aiseat.Decision{}, false
	}
	return aiseat.Decision{
		Index:  best,
		Reason: fmt.Sprintf("activation kill: %s's %d for %s's last %d", bestSrc, bestAmt, st.seatName(bestID), bestLife),
	}, true
}
