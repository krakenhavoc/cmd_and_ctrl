package heuristic

import (
	"math"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_draw_tracks.go is Config.OneDrawFromTrackLethal (#8923, a follow-up
// to #8587, ADR 0247 §3): one_draw_lethal.go's "lethal now, or one card
// short" on the other two ways the bot dies, commander damage (CR 704.6c,
// 903.10a) and poison (CR 704.5c).
//
// OneDrawFromLethal reads only the life track. An opposing commander that
// has dealt the bot 17 and hits for 3 was priced as a body and its
// commander cap, one Giant Growth from killing it; and nothing in removal
// read poison, so an infect creature that puts the bot to 10 on its next
// swing was a body as well.
//
// For opposing creature c:
//
//   - commander damage: c is a commander, and what its hit puts past the
//     bot's blockers (blocksThrough, the bot's best blocks) with the
//     damage it has already dealt reaches the commander-damage limit, or
//     falls short of it by at most one pump's reach;
//   - poison: its seat's infect and toxic attackers' poison past the bot's
//     blockers, with the bot's poison, reaches the poison limit with c and
//     not without it, or falls short by at most one pump's reach with c
//     and by more without it.
//
// Met now is priced at least LethalClockFloor, one pump short at least
// LethalClockFloor × min(1, chance / OneDrawLethalShare). Burn and a hasty
// body add no commander damage or poison, so only a pump counts: a pump
// seen in that seat's hand (KnownByYou), at counterKnownShare, or the
// base rate 1 − (1 − d)^n over its unseen hand plus its next draw, with d
// oneDrawPumpG for a seat that may cast green (its visible commanders'
// colours) and oneDrawPumpOther otherwise. A card the bot has not seen,
// and every library card, never reach the estimate
// (one_draw_tracks_internal_test.go).

// oneDrawPumpReach is the power one unseen pump is taken to add: a Giant
// Growth.
const oneDrawPumpReach = 3

// oneDrawPumpG and oneDrawPumpOther are the share of a Commander deck's 99
// that pump one attacker by oneDrawPumpReach from hand, for a deck that
// may cast green (about 4) and one that may not (about 2). Rough base
// rates, in the style of ADR 0246's counter density.
const (
	oneDrawPumpG     = 0.04
	oneDrawPumpOther = 0.02
)

// cardPumpReach is the power card c, cast from hand, adds to one of
// attackers creatures: the larger of its largest one-creature pump and its
// team pump. 0 for anything else.
func cardPumpReach(c *protocol.CardView, attackers int) int {
	if c == nil || c.Purpose == nil || attackers <= 0 {
		return 0
	}
	r := 0
	if tp := c.Purpose.TeamPump; tp != nil {
		r = tp.Power
	}
	if c.Purpose.Targets != nil {
		for _, e := range *c.Purpose.Targets {
			if e.Pump != nil && e.UntilEndOfTurn != "harm" {
				r = max(r, e.Pump.Power)
			}
		}
	}
	return r
}

// oneDrawPumpChance is the chance opposing seat holds or draws by its next
// turn a pump that covers gap, from public information only, and the
// reach that pump is taken to add.
func (st *state) oneDrawPumpChance(seat string, gap int) (chance float64, reach int) {
	o := st.evals[seat]
	if o == nil || o.Eliminated || seat == st.me || gap <= 0 {
		return 0, 0
	}
	pv := st.oneDrawSeat(seat)
	if pv == nil {
		return 0, 0
	}
	known, seen := 0, 0
	for i := range pv.Hand.Cards {
		c := &pv.Hand.Cards[i]
		if !c.KnownByYou {
			continue
		}
		known++
		seen = max(seen, cardPumpReach(c, 1))
	}
	top := st.oneDrawKnownTop(pv)
	if top != nil {
		// #9263: its next draw is public; it counts as a seen card.
		seen = max(seen, cardPumpReach(top, 1))
	}
	if seen >= gap {
		return counterKnownShare, seen
	}
	if gap > oneDrawPumpReach {
		return 0, 0
	}
	d := oneDrawPumpOther
	if st.oneDrawMayCast(seat, "G") {
		d = oneDrawPumpG
	}
	n := max(o.Hand-known, 0)
	if o.Library > 0 && top == nil {
		n++
	}
	if n == 0 {
		return 0, 0
	}
	return 1 - math.Pow(1-d, float64(n)), oneDrawPumpReach
}

// oneDrawPoisonSwing is the poison seat's infect and toxic attackers put
// past blockers, with and without the creature gone, and whether any of
// them is infect (which a pump grows).
func (st *state) oneDrawPoisonSwing(seat, gone string, blockers []*protocol.CardView) (with, without int, infect bool) {
	var all, left []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		x := &st.view.Battlefield.Cards[i]
		if !isCreature(x) || x.Controller != seat || hasKeyword(x, "defender") {
			continue
		}
		n := poisonOf(x)
		if n <= 0 || combatPower(x) <= 0 {
			continue
		}
		cp := *x
		cp.Power = n
		all = append(all, &cp)
		if x.InstanceID != gone {
			left = append(left, &cp)
		}
		if hasKeyword(x, "infect") {
			infect = true
		}
	}
	if len(all) == 0 {
		return 0, 0, false
	}
	with = blocksThrough(st, st.me, all, blockers)
	if len(left) > 0 {
		without = blocksThrough(st, st.me, left, blockers)
	}
	return with, without, infect
}

// oneDrawTrackFloor is the least removal of opposing creature c is worth
// because it puts its seat's next swing at the bot within one pump of
// lethal commander damage or poison: 0 with the switch off, for a creature
// that changes neither, and for the bot's own or a teammate's.
func (st *state) oneDrawTrackFloor(cfg Config, c *protocol.CardView) float64 {
	if !cfg.OneDrawFromTrackLethal || c == nil || st.view == nil || st.seat == nil || !isCreature(c) {
		return 0
	}
	seat := c.Controller
	if seat == "" || seat == st.me || st.mate(seat) || !st.isOpponent(seat) {
		return 0
	}
	if st.myEval != nil && st.myEval.NoDamage {
		return 0
	}
	share := cfg.OneDrawLethalShare
	if share <= 0 {
		share = oneDrawLethalShare
	}
	priced := func(gap int) float64 {
		if gap <= 0 {
			return cfg.LethalClockFloor
		}
		chance, _ := st.oneDrawPumpChance(seat, gap)
		return min(1, chance/share) * cfg.LethalClockFloor
	}
	blockers := defenderBlockers(st, st.me)
	v := 0.0
	if c.IsCommander && combatPower(c) > 0 {
		through := blocksThrough(st, st.me, []*protocol.CardView{c}, blockers)
		left := st.commanderLethal() - st.seat.CommanderDamage[c.InstanceID]
		if through > 0 && left > 0 {
			v = max(v, priced(left-through))
		}
	}
	with, without, infect := st.oneDrawPoisonSwing(seat, c.InstanceID, blockers)
	if left := st.poisonLimit() - st.seat.Poison; with > without && left > 0 {
		switch {
		case with >= left:
			if without < left {
				v = max(v, cfg.LethalClockFloor)
			}
		case infect:
			gap := left - with
			if chance, reach := st.oneDrawPumpChance(seat, gap); chance > 0 && left-without > reach {
				v = max(v, min(1, chance/share)*cfg.LethalClockFloor)
			}
		}
	}
	return v
}
