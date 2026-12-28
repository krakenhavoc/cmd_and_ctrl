package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// punisher_pick.go is #7828's Config.PunisherPickAtBest: the upkeep's
// draw-punisher removal goes at the card's best pick.
//
// #6626's removesDrawPunisher (waitmain.go) lets removal cast in the
// bot's own upkeep when every pick is an opposing permanent with an
// opponent_draw row, so the draw step does not fire it. Every other pick
// of the same card waits for the main phase (WaitForMain). So the card
// went at the punisher whatever it was worth, and its better picks were
// never compared: KeepBestPick (held_pick.go) has nothing to compare with
// in the upkeep, where holdsRemoval holds nothing. In bot60's audit
// (seed 600027, T7) the bot at 26 life cast Stroke of Midnight at
// Scrawling Crawler (+3.83) to save the 1 life its draw would cost, with
// Avenger of Zendikar (+19.56) on the table.
//
// With the switch on, when the window's decision is such a cast and the
// same card has a pick priced more than HeldPickMargin above it plus what
// the draw step's trigger would cost the bot (LifeCostValue of the life
// it loses), the decision casts the card at that pick instead. A first
// cut held the card for the main phase with its other picks; in its head
// to head one of the two held cards was never cast at all, which is
// #6767's finding that a held answer often never fires. The card is
// spent now either way, so it is spent at its best pick. A draw whose
// loss would kill the bot is still answered at the punisher.

// notePunisherPicks sets st.punisherCardBest, per card with a cast this
// window that removesDrawPunisher exempts, to the card's best-priced
// cast. It is nil otherwise, and atPunisherBest then changes nothing.
func (p *Policy) notePunisherPicks(st *state, moves []legal.Move) {
	st.punisherCardBest = nil
	if !p.cfg.PunisherPickAtBest || !p.cfg.WaitForMain || !p.cfg.KeepAnswers || !st.myTurn || st.step != "upkeep" {
		return
	}
	cards := map[string]bool{}
	for i := range moves {
		if moves[i].Kind == legal.KindCast && p.removesDrawPunisher(st, moves[i]) {
			cards[decode[castParams](moves[i].Params).InstanceID] = true
		}
	}
	if len(cards) == 0 {
		return
	}
	st.punisherCardBest = map[string]heldPickAt{}
	for i := range moves {
		if moves[i].Kind != legal.KindCast {
			continue
		}
		id := decode[castParams](moves[i].Params).InstanceID
		if !cards[id] {
			continue
		}
		v, _ := p.valueOf(st, moves[i])
		if b, ok := st.punisherCardBest[id]; !ok || v > b.value {
			st.punisherCardBest[id] = heldPickAt{index: i, value: v}
		}
	}
}

// atPunisherBest moves decision d to the card's best pick when d is an
// upkeep cast at a draw punisher (removesDrawPunisher) and that pick is
// priced more than HeldPickMargin above d's plus the life the draw step's
// triggers would cost the bot. A plan member at d's move is moved with it.
func (p *Policy) atPunisherBest(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, []aiseat.PlanMember) {
	if len(st.punisherCardBest) == 0 || d.Index < 0 || d.Index >= len(moves) || st.myEval == nil {
		return d, plan
	}
	m := moves[d.Index]
	if m.Kind != legal.KindCast || !p.removesDrawPunisher(st, m) {
		return d, plan
	}
	cp := decode[castParams](m.Params)
	best, ok := st.punisherCardBest[cp.InstanceID]
	if !ok || best.index == d.Index {
		return d, plan
	}
	loss := 0
	for _, t := range cp.Targets {
		if bc := st.bf[t.ID]; t.Kind == "card" && bc != nil {
			loss += drawPunisherLoss(bc)
		}
	}
	loss *= st.stepDraws(p.cfg) // #9577 (draw_step_loss.go)
	life := st.myEval.Life
	if loss >= life && !st.myEval.CantLoseLife {
		// The draw step's draw kills the bot: answer it now.
		return d, plan
	}
	v, _ := p.valueOf(st, m)
	saved := st.w.LifeCostValue(life, loss)
	if best.value <= v+saved+HeldPickMargin {
		return d, plan
	}
	for k := range plan {
		if plan[k].Index == d.Index {
			plan[k].Index, plan[k].Label = best.index, moves[best.index].Label
		}
	}
	return aiseat.Decision{Index: best.index, Reason: fmt.Sprintf("%s; at the card's best pick over the draw punisher (+%.2f)", d.Reason, best.value)}, plan
}

// drawPunisherLoss is the life one card the bot draws makes it lose to
// c's opponent_draw rows: their declared life loss, and the damage of a
// row that may aim at the drawer (Orcish Bowmasters), as drawPunish
// counts them.
func drawPunisherLoss(c *protocol.CardView) int {
	n := 0
	for _, r := range c.AbilityRows {
		if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "opponent_draw" {
			continue
		}
		n += max(r.Purpose.DrawerLosesLife, 0)
		if r.Purpose.Targets != nil {
			for _, t := range *r.Purpose.Targets {
				n += max(t.Damage, 0)
			}
		}
	}
	return n
}
