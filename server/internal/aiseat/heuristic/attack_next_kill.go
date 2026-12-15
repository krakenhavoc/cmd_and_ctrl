package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_next_kill.go — #6609: damage toward next turn's kill
// (Config.AttackTowardKill).
//
// The attack price weighs a point of damage by the seat's threat
// (threatDamageScale), never by how close it puts the seat to dying.
// With three Goblins and Purphoros, God of the Forge on board, the bot
// sent its Goblins at a seat on 14 while another, open too, sat on 7:
// three Goblins put that seat on 4, and next turn the Goblins, Patron
// of the Arts and one Purphoros pump connect for 4 past its two
// blockers. A player sets that kill up; the threat weighting did not
// see it.
//
// With the switch on, an attacker nothing at its seat can block is
// worth Config.NextKillBonus more, shared in proportion to the gap it
// closes, when the attacks still on offer can bring that seat within
// what the bot can deal it on its next turn (nextReach). A seat dies
// three ways, and each is its own track:
//
//   - life: everything but infect, against the seat's life;
//   - poison: infect (and toxic) against the poison it has left (CR
//     704.5c);
//   - commander damage: one of the bot's commanders against the combat
//     damage it has left to deal that seat (CR 704.6c, 903.10a).
//
// The bonus is the best track's. A seat already in reach gets nothing
// more (its kill is set up), and nor does a seat the attacks on offer
// cannot bring there. The kill this turn is lethalPush's.

// killTrack is one way a seat can die: how much it has left, what the
// attacks already declared at it put on that track, and what the bot
// can deal it there next turn.
type killTrack struct {
	name     string
	left     int
	declared int
	reach    int
	// counts reports whether an attacker's damage goes on this track,
	// and how much.
	counts func(c *protocol.CardView) int
}

// nextKillValue is the attack's share of NextKillBonus at seat def, and
// the reason's tail. Zero when the switch is off, when something at the
// seat can block atk, and when no track's gap is one this turn's
// attacks on offer can close.
func (p *Policy) nextKillValue(st *state, atk *protocol.CardView, def *SeatEval, available []*protocol.CardView) (float64, string) {
	if !p.cfg.AttackTowardKill || p.cfg.NextKillBonus <= 0 || def == nil || def.Life <= 0 || canBeBlockedAt(st, def.ID, atk) {
		return 0, ""
	}
	seat := st.seatByID(def.ID)
	if seat == nil {
		return 0, ""
	}
	best, why := 0.0, ""
	for _, tr := range st.killTracks(def, seat) {
		c := tr.counts(atk)
		if c <= 0 {
			continue
		}
		gap := tr.left - tr.declared - tr.reach
		if tr.left-tr.declared <= 0 || gap <= 0 {
			continue
		}
		// What the attacks still on offer can put on this track at this
		// seat unblocked, this attacker included.
		closable := c
		for _, o := range available {
			if o.InstanceID == atk.InstanceID || o.AttackingTarget != "" || canBeBlockedAt(st, def.ID, o) {
				continue
			}
			closable += tr.counts(o)
		}
		if closable < gap {
			continue
		}
		v := p.cfg.NextKillBonus * float64(min(c, gap)) / float64(gap)
		if v > best {
			best = v
			why = fmt.Sprintf(" (toward next turn's kill: %s %d, reach %d)", tr.name, tr.left-tr.declared, tr.reach)
		}
	}
	return best, why
}

// seatByID is the view's seat with this ID, or nil.
func (st *state) seatByID(id string) *protocol.PlayerView {
	for i := range st.view.Seats {
		if st.view.Seats[i].ID == id {
			return &st.view.Seats[i]
		}
	}
	return nil
}

// killTracks is the ways seat def can die, each with what the bot can
// deal it there on its next turn.
func (st *state) killTracks(def *SeatEval, seat *protocol.PlayerView) []killTrack {
	next := st.nextSwing()
	var blockers []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == def.ID && isCreature(c) {
			blockers = append(blockers, c) // untapped by then
		}
	}
	var lifeSwing, poisonSwing []*protocol.CardView
	for _, c := range next {
		if hasKeyword(c, "infect") {
			poisonSwing = append(poisonSwing, c)
		} else {
			lifeSwing = append(lifeSwing, c)
		}
	}
	declared := func(counts func(*protocol.CardView) int) int {
		n := 0
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller == st.me && c.AttackingTarget == def.ID && !canBeBlockedAt(st, def.ID, c) {
				n += counts(c)
			}
		}
		return n
	}
	var out []killTrack
	if !def.CantLoseLife {
		life := func(c *protocol.CardView) int {
			if hasKeyword(c, "infect") {
				return 0
			}
			return combatPower(c)
		}
		out = append(out, killTrack{name: "life", left: def.Life, declared: declared(life), counts: life,
			reach: unblockedPower(st, def.ID, lifeSwing, blockers)})
	}
	poison := func(c *protocol.CardView) int {
		n := toxic(c)
		if hasKeyword(c, "infect") {
			n += combatPower(c)
		}
		return n
	}
	pReach := 0
	if len(poisonSwing) > 0 {
		pReach = unblockedPower(st, def.ID, poisonSwing, blockers)
	}
	out = append(out, killTrack{name: "poison", left: poisonLethal - seat.Poison, declared: declared(poison), counts: poison, reach: pReach})
	cmdrLethal := 21
	if s := st.view.Settings; s != nil && s.CommanderDamage > 0 {
		cmdrLethal = s.CommanderDamage
	}
	for _, c := range next {
		if !c.IsCommander {
			continue
		}
		id := c.InstanceID
		mine := func(a *protocol.CardView) int {
			if a.InstanceID == id {
				return combatPower(a)
			}
			return 0
		}
		out = append(out, killTrack{name: "commander damage", left: cmdrLethal - seat.CommanderDamage[id], declared: declared(mine), counts: mine,
			reach: unblockedPower(st, def.ID, []*protocol.CardView{c}, blockers)})
	}
	return out
}

// nextSwing is the bot's creatures as they can attack on its next turn:
// untapped and no longer summoning sick, pumped by the team pumps of its
// own it can pay for with every mana source it has (Purphoros, God of
// the Forge's {2}{R}: +1/+0). The pumps are a guess at the turn, not a
// plan: the cheapest row's activations, its whole mana spent on them.
func (st *state) nextSwing() []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) || hasKeyword(c, "defender") || combatPower(c) <= 0 {
			continue
		}
		cp := *c
		cp.Tapped, cp.SummoningSick, cp.AttackingTarget = false, false, ""
		out = append(out, &cp)
	}
	if len(out) == 0 {
		return nil
	}
	var pump *protocol.PumpView
	cost := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me {
			continue
		}
		for j := range c.ActivatedAbilities {
			ab := &c.ActivatedAbilities[j]
			if ab.Purpose == nil || ab.Purpose.TeamPump == nil || ab.Purpose.TeamPumpPerCreature || ab.TapCost ||
				ab.ManaCost == "" || strings.Contains(ab.ManaCost, "X") {
				continue
			}
			mv := parseManaCost(ab.ManaCost, 0).total()
			if mv <= 0 {
				continue
			}
			if pump == nil || mv < cost {
				pump, cost = ab.Purpose.TeamPump, mv
			}
		}
	}
	if pump == nil {
		return out
	}
	n := min(st.manaSourcesTotal()/cost, 3)
	for _, c := range out {
		c.Power += n * pump.Power
		c.Toughness += n * pump.Toughness
	}
	return out
}
