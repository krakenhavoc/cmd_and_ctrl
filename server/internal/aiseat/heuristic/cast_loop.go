package heuristic

import (
	"context"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// cast_loop.go — Config.StopCastLoops (data70): the bot stops a loop of
// casts that only it can stop.
//
// Seed 7007407 (lcc-ahoy-mateys): Marauding Raptor makes creature spells
// cost {1} less and deals 2 damage to each other creature that enters
// under its controller; Pitiless Plunderer makes a Treasure when another
// of its controller's creatures dies; Oathsworn Vampire may be cast from
// the graveyard in a turn its controller gained life. So the Vampire
// costs {B}, the Treasure pays it, the Raptor kills it as it enters, and
// the Plunderer pays for the next cast. Every cast was the same decision
// at the same price, and the game ran out the arena's 30-minute wall in
// one postcombat main phase.
//
// Every action in the loop is optional, so it is no draw (CR 104.4b),
// and CR 732.2a has its controller choose how many times it goes round.
// The engine's breaker (game/loop_breaker.go) restarts its count at each
// player decision, and a cast is one, so it cannot see this loop; nor
// can StopOptionalLoops (optional_loop.go), which counts "you may"
// trigger prompts. So the policy counts its own casts this turn by the
// move's label, which names the card and where it is cast from and is the
// same every time round. Past castLoopCap it no longer offers itself that
// cast. The cap is optionalLoopCap's: no turn outside a loop casts the
// same spell twenty-five times.

// castLoopCap is how many times in one turn the policy casts the same
// move before it reads the cast as a loop and leaves it.
const castLoopCap = optionalLoopCap

// decideCapped is decide without the casts this turn has already made
// castLoopCap times, and counts the cast it chooses. With
// Config.StopCastLoops off it is decide.
func (p *Policy) decideCapped(ctx context.Context, in aiseat.Input) (aiseat.Decision, []aiseat.PlanMember, error) {
	if !p.cfg.StopCastLoops {
		return p.decide(ctx, in)
	}
	me, turn := in.Seat.String(), in.View.Turn.Seq
	p.mu.Lock()
	if h := p.castsThisTurn; h != nil && (h.seat != me || h.turn != turn) {
		p.castsThisTurn = nil
	}
	var keep []int
	if h := p.castsThisTurn; h != nil {
		for i, m := range in.Moves {
			if m.Kind != legal.KindCast || h.counts[m.Label] < castLoopCap {
				keep = append(keep, i)
			}
		}
	}
	p.mu.Unlock()
	run := in
	if len(keep) > 0 && len(keep) < len(in.Moves) {
		run.Moves = make([]legal.Move, len(keep))
		for j, i := range keep {
			run.Moves[j] = in.Moves[i]
		}
	} else {
		keep = nil
	}
	d, plan, err := p.decide(ctx, run)
	if err != nil {
		return d, plan, err
	}
	if keep != nil {
		if d.Index >= 0 && d.Index < len(keep) {
			d.Index = keep[d.Index]
		}
		for k := range plan {
			if plan[k].Index >= 0 && plan[k].Index < len(keep) {
				plan[k].Index = keep[plan[k].Index]
			}
		}
	}
	if d.Index >= 0 && d.Index < len(in.Moves) && in.Moves[d.Index].Kind == legal.KindCast {
		p.mu.Lock()
		if p.castsThisTurn == nil {
			p.castsThisTurn = &turnPickCounts{seat: me, turn: turn, counts: map[string]int{}}
		}
		p.castsThisTurn.counts[in.Moves[d.Index].Label]++
		p.mu.Unlock()
	}
	return d, plan, err
}
