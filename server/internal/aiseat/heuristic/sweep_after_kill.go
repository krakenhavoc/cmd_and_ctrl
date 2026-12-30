package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_after_kill.go is Config.SweepAfterKill (#6724): when the bot's
// all-in swing already kills a seat this turn, a sweep waits for the
// second main phase.
//
// In two of the games the heuristic lost to the pin (#3615 round 11,
// curated A 1018 and C 1020 sw, seeds 1000–1023) the swing on board
// killed a seat and the bot cast a sweep in its first main phase
// instead: Wrath of God with three attackers facing a seat at 4 and no
// blockers, and an overloaded Vandalblast whose Hangarback Walker left
// four flying Thopters to block a swing that had killed a seat at 23.
// Neither kill happened. A sweep cast after combat does what it would
// have done before it, so in the first main phase, with a seat the
// swing kills (the kill search's own count, lethalBoardOf) and the bot's
// pick a sweep after which the swing kills fewer seats (the creatures it
// removes neither attack nor block) and whose line kills no more
// (lineKills), the bot plays its best land drop or goes to combat
// instead. A sweep after which the swing still kills as many (Olivia's
// Wrath clearing every blocker and sparing the Vampires, Austere
// Command's artifacts and enchantments) is left alone.
//
// Config.SweepAfterKillTokens (#7738): the swing after the sweep also
// meets the creature tokens its deaths make. The C 1020 Vandalblast
// destroyed a Hangarback Walker, and the four flying Thopters it left
// blocked the swing; counting the Walker only as a blocker gone read
// the sweep as clearing the way. Each defender's creature that the
// sweep kills (sweepDeaths: an exile or a bounce is no death) adds the
// tokens its own self_dies rows declare (selfDiesTokenBodies, the count
// a sweep's price already reads), times one plus that player's
// death_extra_triggers (Teysa), as untapped blockers.

// sweepAfterKill is the move that replaces a sweep in this window, and
// whether d is one to replace.
func (p *Policy) sweepAfterKill(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.SweepAfterKill || st.view == nil || d.Index < 0 || d.Index >= len(moves) {
		return d, false
	}
	m := moves[d.Index]
	if m.Kind == legal.KindActivate {
		return p.activatedSweepAfterKill(st, moves, d, m)
	}
	if !st.sorcerySpeed || st.step != "precombat_main" || m.Kind != legal.KindCast {
		return d, false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil {
		return d, false
	}
	var sweeps []protocol.SweepView
	for _, pv := range castPurposeViews(card, cp) {
		if pv.Sweep != nil {
			sweeps = append(sweeps, *pv.Sweep)
		}
	}
	if len(sweeps) == 0 {
		return d, false
	}
	b := p.lethalBoardOf(st)
	var dead *SeatEval
	alone := 0
	for _, o := range b.opps {
		if b.baseHits[o.ID] >= o.Life {
			alone++
			if dead == nil {
				dead = o
			}
		}
	}
	if dead == nil {
		return d, false
	}
	// A sweep after which the swing still kills as many seats (Olivia's
	// Wrath clearing every blocker and sparing the Vampires, Austere
	// Command's artifacts) is cast now.
	if st.sweptSwingKills(p.cfg, sweeps, cp, b.opps) >= alone {
		return d, false
	}
	// A sweep that opens a bigger kill than the swing alone (its line
	// kills more seats) is cast now.
	if cost, ok := st.planCastCost(m, card, cp); ok {
		if k := p.killPieceOf(st, d.Index, m, card, cp, cost, b); k != nil {
			if plan, ok := p.lineKills(st, b, []*killPiece{k}, nil); ok && plan.kills > alone {
				return d, false
			}
		}
	}
	return p.swingFirst(st, moves, d, dead, card)
}

// activatedSweepAfterKill is Config.SweepAfterKillActivated (#9042):
// the same wait for a sweep an activated row of the bot's own permanent
// declares. At judged111 seed 11110405 round 10 the bot cast Kaza, Roil
// Chaser for its own lethal line (two 5/5 flying Dragon Elementals and
// a hasty Kaza into a seat at 9 with no creature), then activated
// Nevinyrral's Disk in the same first main phase: the Disk destroyed
// all three attackers, the seat lived, and the bot died two rounds
// later. The row is an activation, so the cast-only check above never
// read it. The activation's targets stand in for a cast's; there is no
// X and no kill line of its own to weigh.
func (p *Policy) activatedSweepAfterKill(st *state, moves []legal.Move, d aiseat.Decision, m legal.Move) (aiseat.Decision, bool) {
	// An activation can wait past the first main phase into the
	// beginning of combat, where the replay of 11110405 used the Disk
	// once the main phase held it: both come before attackers.
	if !p.cfg.SweepAfterKillActivated || !st.myTurn {
		return d, false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	pv := rowPurpose(src, ap.AbilityIndex)
	if src == nil || src.Controller != st.me || pv == nil || pv.Sweep == nil {
		return d, false
	}
	if st.step == "declare_attackers" || st.step == "declare_blockers" {
		// Also in response: the replay's Disk answered an opponent's
		// Swords to Plowshares at one attacker, and took the other two.
		return p.sweepAfterDamage(st, moves, d, src, *pv.Sweep, ap.Targets)
	}
	if len(st.view.Stack.Cards) > 0 || len(st.view.StackItems) > 0 ||
		(st.step != "precombat_main" && st.step != "begin_combat") {
		return d, false
	}
	// The kill search's board is read only in the first main phase, so
	// the swing is counted here the way sweptSwingKills counts it after
	// the sweep: combat alone, with nothing removed.
	var opps []*SeatEval
	for _, o := range st.opps {
		if !o.Eliminated && o.Life > 0 && !o.CantLoseLife {
			opps = append(opps, o)
		}
	}
	var dead *SeatEval
	alone := 0
	for _, o := range opps {
		if st.sweptSwingKills(p.cfg, nil, castParams{}, []*SeatEval{o}) > 0 {
			alone++
			if dead == nil {
				dead = o
			}
		}
	}
	if dead == nil {
		return d, false
	}
	// A sweep after which the swing still kills as many seats is used now.
	if st.sweptSwingKills(p.cfg, []protocol.SweepView{*pv.Sweep}, castParams{Targets: ap.Targets}, opps) >= alone {
		return d, false
	}
	return p.swingFirst(st, moves, d, dead, src)
}

// sweepAfterDamage is the same wait inside the bot's own combat: once
// its attackers are declared, a sweep that removes one of them waits
// for combat damage. In the 11110405 replay the Disk, held through the
// first main phase and the beginning of combat, was used in the declare
// attackers step with the three lethal attackers already swinging. A
// symmetric sweep takes the blockers that would have killed them too, so
// after damage it still does everything it did before, and the damage
// comes first.
func (p *Policy) sweepAfterDamage(st *state, moves []legal.Move, d aiseat.Decision, src *protocol.CardView, sweep protocol.SweepView, targets []targetRef) (aiseat.Decision, bool) {
	sweeps, spares := st.countedSweeps([]protocol.SweepView{sweep}, targets)
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.AttackingTarget == "" || spares[c.InstanceID] {
			continue
		}
		for j := range sweeps {
			if st.sweepShare(c, &sweeps[j], 0) >= 0.5 {
				for k := range moves {
					if moves[k].Kind == legal.KindPass {
						return aiseat.Decision{Index: k, Reason: fmt.Sprintf("%s's attack deals its damage first: %s waits for it", c.Name, src.Name)}, true
					}
				}
				return d, false
			}
		}
	}
	return d, false
}

// sweptSwingKills is how many of the opponents in opps the bot's
// all-in swing kills once the sweeps, cast with cp, have resolved: the
// creatures they remove (sweepShare, counted amounts read on this
// board) neither attack nor block, the creature tokens they give an
// opponent for them (sweep_returns.go) block, and under
// SweepAfterKillTokens so do the creature tokens their deaths make
// (sweptDeathTokens).
func (st *state) sweptSwingKills(cfg Config, sweeps []protocol.SweepView, cp castParams, opps []*SeatEval) int {
	sweeps, spares := st.countedSweeps(sweeps, cp.Targets)
	removed := func(c *protocol.CardView) bool {
		if spares[c.InstanceID] {
			return false
		}
		for j := range sweeps {
			if st.sweepShare(c, &sweeps[j], cp.XValue) >= 0.5 {
				return true
			}
		}
		return false
	}
	var attackers []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) || c.Tapped || c.SummoningSick || c.AttackingTarget != "" ||
			hasKeyword(c, "defender") || hasRestriction(c, "cant_attack") || removed(c) {
			continue
		}
		attackers = append(attackers, c)
	}
	given := st.sweepReturns(cfg, sweeps, func(c *protocol.CardView, s *protocol.SweepView) float64 {
		if spares[c.InstanceID] {
			return 0
		}
		return st.sweepShare(c, s, cp.XValue)
	})
	var dead map[string]bool
	if cfg.SweepAfterKillTokens {
		dead = st.sweepDeaths(sweeps, cp.XValue, spares)
	}
	kills := 0
	for _, o := range opps {
		var blockers []*protocol.CardView
		for _, c := range defenderBlockers(st, o.ID) {
			if !removed(c) {
				blockers = append(blockers, c)
			}
		}
		if g := given[o.ID]; g != nil {
			for i := range g.tokens {
				blockers = append(blockers, &g.tokens[i])
			}
		}
		if cfg.SweepAfterKillTokens {
			blockers = append(blockers, st.sweptDeathTokens(o.ID, dead)...)
		}
		if lethalCombat(st, o.ID, attackers, blockers) >= o.Life {
			kills++
		}
	}
	return kills
}

// sweptDeathTokens is the creature tokens seat's creatures in dead make
// on dying, each untapped and able to block: their own self_dies rows'
// bodies (selfDiesTokenBodies), times one plus seat's
// death_extra_triggers.
func (st *state) sweptDeathTokens(seat string, dead map[string]bool) []*protocol.CardView {
	if len(dead) == 0 {
		return nil
	}
	var out []*protocol.CardView
	times := 1 + st.deathExtraOf(seat)
	for _, c := range st.bfCards() {
		if c.Controller != seat || !dead[c.InstanceID] {
			continue
		}
		for _, b := range selfDiesTokenBodies(c) {
			out = append(out, b)
			for k := 1; k < times; k++ {
				extra := *b
				extra.InstanceID = fmt.Sprintf("%s-x%d", b.InstanceID, k)
				out = append(out, &extra)
			}
		}
	}
	return out
}
