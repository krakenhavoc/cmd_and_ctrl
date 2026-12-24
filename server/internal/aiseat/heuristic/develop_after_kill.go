package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// develop_after_kill.go is Config.DevelopAfterKill (#6724): when the
// bot's all-in swing already kills a seat this turn, a cast that adds
// nothing to that swing or to a kill waits for the second main phase.
//
// In the lost game A 5022 sw (#3615 round 9, seq 1944) Craterhoof had
// resolved and 30-power tramplers faced a seat on 12; the bot cast
// Dryad of the Ilysian Grove, Oracle of Mul Daya and Circuitous Route
// from a 12-card library first, and the game ended before combat. A
// first version (#6783) deferred every cast and lost six judged
// positions whose precombat cast adds to the turn: Olivia's Wrath
// clears the blockers, Malakir Bloodwitch drains, Viscera Seer
// sacrifices for a kill.
//
// The test of "adds to the attack" is the kill search's own: a cast
// that is no piece of any kill line (killPieceOf is nil: no burn, drain,
// cast-payoff fodder, team or target pump, haste body, can't-block,
// blocker removal or amplifier) and that sweeps nothing (sweepAfterKill
// is that rule), enchants nothing, picks no creature or opposing
// permanent and has no row the kill search cannot read (onlyDevelops)
// does nothing for this combat. It is as good in the second
// main phase, and casting it first spends mana a trick could use and
// hands the table a priority window before the kill. A creature that
// only a static grant would make hasty is not read (the view shows no
// haste on a card in hand); the swing still kills its seat without it.
func (p *Policy) developAfterKill(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.DevelopAfterKill || st.view == nil || !st.myTurn || !st.sorcerySpeed || st.step != "precombat_main" ||
		d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindCast {
		return d, false
	}
	m := moves[d.Index]
	cp := decode[castParams](m.Params)
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if card == nil || isLand(card) || isType(card, "aura") || !onlyDevelops(card) {
		return d, false
	}
	// The view stamps a card's rows in the hand and on the battlefield
	// only: a permanent cast from anywhere else (the commander from the
	// command zone, judged-7e6d0215-1326-s1's The Ur-Dragon with Miirym
	// out) shows none, so its cast is not read as development.
	if cp.FromZone != "" && cp.FromZone != "hand" && isPermanentSpell(card) {
		return d, false
	}
	for _, pv := range castPurposeViews(card, cp) {
		if pv.Sweep != nil {
			return d, false
		}
	}
	for _, t := range cp.Targets {
		if t.Kind == "player" {
			continue
		}
		c := st.bf[t.ID]
		if c == nil || c.Controller != st.me || isCreature(c) {
			return d, false
		}
	}
	b := p.lethalBoardOf(st)
	// With a drain line or pings in reach the swing is not the turn's
	// only kill, and the order of the turn is the kill search's call
	// (do-not-sacrifice-the-commander: Night's Whisper is cast before
	// Viscera Seer drains the seat at 3, whatever the swing does at 15).
	if b.drains || b.pings > 0 || deathDrainsOnOffer(st, b, moves) {
		return d, false
	}
	var dead *SeatEval
	for _, o := range b.opps {
		if b.baseHits[o.ID] >= o.Life {
			dead = o
			break
		}
	}
	if dead == nil {
		return d, false
	}
	cost, ok := st.planCastCost(m, card, cp)
	if !ok || p.killPieceOf(st, d.Index, m, card, cp, cost, b) != nil {
		return d, false
	}
	if d2, ok := p.killPieceFirst(st, moves, d, b, card, cost); ok {
		// #7576 (kill_piece_first.go): a piece of the kill goes first.
		return d2, true
	}
	return p.swingFirst(st, moves, d, dead, card)
}

// swingFirst replaces d, a cast that waits for the second main phase
// because the swing kills dead, with the best land drop on offer, or
// with passing to combat.
func (p *Policy) swingFirst(st *state, moves []legal.Move, d aiseat.Decision, dead *SeatEval, card *protocol.CardView) (aiseat.Decision, bool) {
	name := dead.ID
	for _, s := range st.view.Seats {
		if s.ID == dead.ID {
			name = s.Name
		}
	}
	return p.landOrCombat(st, moves, d, fmt.Sprintf("the swing kills %s: %s waits for the second main phase", name, card.Name))
}

// landOrCombat replaces d with the best land drop on offer, or with
// passing to combat, for the reason why.
func (p *Policy) landOrCombat(st *state, moves []legal.Move, d aiseat.Decision, why string) (aiseat.Decision, bool) {
	pass, best, bestVal := -1, -1, p.cfg.PassThreshold
	for i := range moves {
		switch moves[i].Kind {
		case legal.KindPass:
			if pass < 0 {
				pass = i
			}
		case legal.KindLand:
			if len(st.generalVals) == len(moves) && st.generalVals[i] > bestVal {
				best, bestVal = i, st.generalVals[i]
			}
		}
	}
	if best >= 0 {
		return aiseat.Decision{Index: best, Reason: fmt.Sprintf("land drop (+%.2f); %s", bestVal, why)}, true
	}
	if pass >= 0 {
		return aiseat.Decision{Index: pass, Reason: why}, true
	}
	return d, false
}

// onlyDevelops reports whether card has no row that could change this
// turn's combat or kill where the kill search does not look: no
// triggered or activated row (Malakir Bloodwitch's undeclared drain,
// The Ur-Dragon's attack draws, a sacrifice outlet, judged-f7c3a541-
// 1604-s1 and judged-7e6d0215-1326-s1), and no static row that reads as
// a pump, a keyword grant or a rule on attacks, blocks, damage or life.
// What is left is a land rule (Dryad of the Ilysian Grove, Oracle of
// Mul Daya), a cost rule or a plain body.
func onlyDevelops(card *protocol.CardView) bool {
	for _, r := range card.AbilityRows {
		switch r.Kind {
		case "triggered", "activated":
			return false
		case "static":
			l := strings.ToLower(r.Label)
			for _, w := range []string{"+", "haste", "block", "attack", "damage", "life", "have ", "gain "} {
				if strings.Contains(l, w) {
					return false
				}
			}
		}
	}
	return true
}

// deathDrainsOnOffer reports whether a death payoff is on the bot's
// battlefield (a drain row the kill search reads, or any row declared
// death_payoff) and a sacrifice outlet is in reach: one the view marks
// (b.outlet), or an activation on offer that sacrifices a creature (a
// view captured before the mark, as Viscera Seer's in
// do-not-sacrifice-the-commander).
func deathDrainsOnOffer(st *state, b lethalBoard, moves []legal.Move) bool {
	rows := false
	for i := range b.drainBodies {
		rows = rows || len(b.drainBodies[i].rows) > 0
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me {
			continue
		}
		for _, r := range c.AbilityRows {
			rows = rows || (r.Kind == "triggered" && r.Purpose != nil && r.Purpose.DeathPayoff)
		}
	}
	if !rows {
		return false
	}
	if b.outlet {
		return true
	}
	for i := range moves {
		if moves[i].Kind == legal.KindActivate && strings.Contains(moves[i].Label, "Sacrifice a creature") {
			return true
		}
	}
	return false
}

// landBeforeKill is Config.LandBeforeKill (#6724): a kill line's cast
// waits for the turn's untapped land drop.
//
// The kill search (lethal_search.go) makes its line's first move, and
// the land-drop rules (land_hold.go) run only after the ordinary scoring,
// so a line that casts a finisher went before the land. In
// judged-3472ab9b-1034-s0 the bot cast Craterhoof Behemoth (six mana
// after Goreclaw) from five Forests and a mana creature with a Forest in
// hand: the Forest first pays for it from lands, and both Llanowar Elves
// and Boreal Druid attack, each a 9/9 trampler under the pump. A land
// that enters untapped is only more mana for the line, which is decided
// again in the next window with it counted.
func (p *Policy) landBeforeKill(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.LandBeforeKill || st.view == nil || !st.myTurn || !st.sorcerySpeed ||
		d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindCast {
		return d, false
	}
	best := -1
	for i := range moves {
		if moves[i].Kind != legal.KindLand {
			continue
		}
		c := st.castSource(decode[castParams](moves[i].Params).InstanceID)
		if c == nil || !p.landEntersUntapped(st, c) {
			continue
		}
		if best < 0 || (typeLineWord(c.TypeLine, "basic") && !typeLineWord(st.castSource(decode[castParams](moves[best].Params).InstanceID).TypeLine, "basic")) {
			best = i
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("land drop before the %s", d.Reason)}, true
}
