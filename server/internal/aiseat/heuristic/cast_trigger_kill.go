package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// cast_trigger_kill.go is Config.CastTriggersKillPick (#10390): a spell
// is not aimed at a seat that the bot's own cast triggers kill first.
//
// A "whenever you cast" row (Guttersnipe's 2 damage to each opponent,
// Firebrand Archer's 1) triggers on the cast and resolves before the
// spell does (CR 601.2i, CR 603.3). Veyran, Voice of Duality makes each
// of them trigger an additional time for an instant or sorcery (CR
// 603.2d). Seed 19510901, round 9, seq 2286: the izzet-spellslinger seat
// controlled all three and cast Lightning Strike at the seat on 2
// (+27.85, the kill), not at the seat on 19 (+2.94). Its six triggers
// killed the seat on 2, and the Strike, with no legal target left, did
// not resolve (CR 608.2b). The seat on 19 took nothing from it.
//
// data180's pendingDrainsAt and #10379's pendingEachDrains count drains
// already on the stack; these triggers fire only once the spell is
// cast, so neither saw them. With the switch on, a cast whose every
// target is an opponent that the cast's own each-opponent triggers,
// with the bot's doublers, and the drains already on their way take to
// 0 is declined, as a spell that does nothing. And a cast is credited
// with LethalBonus for each opponent it does not target whose last life
// those triggers take: a single card's kill is no line lethal_search.go
// looks for, so the Strike at the seat on 19 was priced as 3 damage and
// a pass beat it. With both, seq 2286 aims the Strike at the seat on 19
// and its triggers still kill the seat on 2.

// castTriggerFizzle is the price of a cast whose targets its own cast
// triggers kill first: below passing, as an empty cast is.
const castTriggerFizzle = emptyReturnValue

// castTriggerHits is the damage and life loss the bot's own cast
// triggers deal each opponent when it casts card as cp says, before the
// spell resolves, with each extra trigger its permanents give an
// instant or sorcery (Veyran).
func (st *state) castTriggerHits(card *protocol.CardView, cp castParams) int {
	k := &killPiece{
		creature: isCreature(card),
		instSorc: isType(card, "instant") || isType(card, "sorcery"),
		mv:       manaValue(card.ManaCost, cp.XValue),
	}
	extra := 0
	if k.instSorc {
		extra = st.instantSorceryExtra(st.me)
	}
	n := 0
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.Unimplemented {
			continue
		}
		for i := range b.AbilityRows {
			r := &b.AbilityRows[i]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.CastPayoff == nil {
				continue
			}
			pay := *r.Purpose.CastPayoff
			if pay.FirstEachTurn || pay.FromHand && cp.FromZone != "hand" || !castPays(pay, k) {
				continue
			}
			n += (max(pay.DamageEachOpponent, 0) + max(pay.LoseLifeEachOpponent, 0)) * (1 + extra)
		}
	}
	return n
}

// castTriggersKillPicks reports whether every target of the cast is an
// opponent that its own cast triggers take to 0 or less first.
func (p *Policy) castTriggersKillPicks(st *state, card *protocol.CardView, cp castParams) bool {
	if !p.cfg.CastTriggersKillPick || card == nil || card.Unimplemented || len(cp.Targets) == 0 {
		return false
	}
	targets := spellTargets(card, cp)
	if len(targets) == 0 {
		return false
	}
	for _, t := range targets {
		if t.Kind != "player" || t.ID == st.me || st.mate(t.ID) {
			return false
		}
		e := st.evals[t.ID]
		if e == nil || e.Eliminated || e.CantLoseLife {
			return false
		}
	}
	hits := st.castTriggerHits(card, cp)
	if hits <= 0 {
		return false
	}
	for _, t := range targets {
		if st.evals[t.ID].Life-hits-st.pendingDrainsAt(p.cfg, t.ID) > 0 {
			return false
		}
	}
	return true
}

// castTriggerKillValue is LethalBonus for each opponent the cast does not
// target whose last life its own cast triggers take: a cast is how those
// triggers kill, and a single card is not a line lethal_search.go looks
// for. A targeted seat is left to the target's own price, and a cast
// whose every target dies first is declined (castTriggersKillPicks).
func (p *Policy) castTriggerKillValue(st *state, card *protocol.CardView, cp castParams) float64 {
	if !p.cfg.CastTriggersKillPick || card == nil || card.Unimplemented {
		return 0
	}
	hits := st.castTriggerHits(card, cp)
	if hits <= 0 {
		return 0
	}
	targeted := map[string]bool{}
	for _, t := range spellTargets(card, cp) {
		if t.Kind == "player" {
			targeted[t.ID] = true
		}
	}
	var v float64
	for i := range st.view.Seats {
		seat := st.view.Seats[i].ID
		e := st.evals[seat]
		if seat == st.me || st.mate(seat) || st.ally(seat) || targeted[seat] || e == nil || e.Eliminated || e.CantLoseLife {
			continue
		}
		if left := e.Life - st.pendingDrainsAt(p.cfg, seat); left > 0 && left <= hits {
			v += p.cfg.LethalBonus
		}
	}
	return v
}
