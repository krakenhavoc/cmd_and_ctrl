package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_spread.go: spread the table's pressure across its seats (#7943,
// Config.SpreadAttacks; owner decision 2026-12-25).
//
// Every heuristic seat reads the same board the same way, so the seat
// with the fewest blockers drew every bot's attackers in the same round:
// #8030's measurement had it losing about twice an average seat's life
// a round, with three bots all swinging at it in 15–21% of the rounds
// (dogpiles). Widening the threat scale (#8030 option 3) did not move
// that, because most of the damage comes from the open-seat rules and
// the attack plans, not from the scale.
//
// So the bot looks at what each opponent has lost since the bot's own
// last turn ended (PlayerView.life_lost_since_turn_of): the life the
// other seats took from it this round. A seat that lost more than the other
// opponents' average is already under pressure:
//
//   - a point of ordinary damage there is worth SpreadWeight less for
//     each point of that excess, down to SpreadFloor (spreadScale), and
//   - with SpreadHardHit or more of excess it is no open door: #6609's
//     open-seat rules stop sending attackers past a blocked seat to it,
//     the attrition plan tries it last (hitHard), and a race at it is
//     weighed a turn slower than an as-fast race elsewhere
//     (spreadRaceKey).
//
// A kill this turn is never discounted: an all-in push, a lethal attack
// and a winning swing are priced as before, so the bot never passes up
// a kill to spread its damage.

// spreadExcess is how much more life seat def has lost this round,
// since the bot's own last turn ended, than the average of the bot's
// other live opponents. Every seat is read over the same span
// (PlayerView.life_lost_since_turn_of under the bot's own ID), so the
// seat just after a dogpiled one does not look like the least hit. 0
// with the knob off, with one opponent, or when def lost no more than
// the rest.
func (p *Policy) spreadExcess(st *state, def string) float64 {
	if !p.cfg.SpreadAttacks || st.view == nil || len(st.opps) < 2 {
		return 0
	}
	lost := func(id string) (int, bool) {
		s := st.seatByID(id)
		if s == nil {
			return 0, false
		}
		return s.LifeLostSinceTurnOf[st.me], true
	}
	mine, ok := lost(def)
	if !ok {
		return 0
	}
	// #9588: under one team life (CR 810.4, 810.9) a point dealt to
	// def's teammate came off def's total too, so the loss is the
	// team's, and def's teammates are no other opponent to compare it
	// with. At a Two-Headed Giant table that leaves no one, and nothing
	// is spread.
	byTeam := p.cfg.TeamSpread && st.teamPlay()
	if byTeam {
		for _, o := range st.opps {
			if o.ID != def && st.sameTeam(o.ID, def) {
				if l, ok := lost(o.ID); ok {
					mine += l
				}
			}
		}
	}
	if mine <= 0 {
		return 0
	}
	var sum float64
	n := 0
	for _, o := range st.opps {
		if o.ID == def || (byTeam && st.sameTeam(o.ID, def)) {
			continue
		}
		if l, ok := lost(o.ID); ok {
			sum += float64(l)
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return max(float64(mine)-sum/float64(n), 0)
}

// spreadScale is what a point of ordinary damage at def is worth, as a
// multiple of its unspread worth: 1 less SpreadWeight per point of
// spreadExcess, never below SpreadFloor.
func (p *Policy) spreadScale(st *state, def string) float64 {
	x := p.spreadExcess(st, def)
	if x <= 0 {
		return 1
	}
	return max(1-p.cfg.SpreadWeight*x, p.cfg.SpreadFloor)
}

// hitHard reports whether def has lost SpreadHardHit or more life past
// the other opponents' average this round: no open door for the
// open-seat rules.
func (p *Policy) hitHard(st *state, def string) bool {
	return p.cfg.SpreadHardHit > 0 && p.spreadExcess(st, def) >= float64(p.cfg.SpreadHardHit)
}

// hitHardLast moves the seats hitHard reports behind the rest, each
// group in the order given: the attrition plan, which takes the first
// seat with a line, tries a seat the table already hit hard only when
// no other seat has one.
func (p *Policy) hitHardLast(st *state, order []*SeatEval) []*SeatEval {
	if p.cfg.SpreadHardHit <= 0 || !p.cfg.SpreadAttacks {
		return order
	}
	var hard []*SeatEval
	out := make([]*SeatEval, 0, len(order))
	for _, def := range order {
		if p.hitHard(st, def.ID) {
			hard = append(hard, def)
		} else {
			out = append(out, def)
		}
	}
	return append(out, hard...)
}

// spreadRaceKey is the race's key as planRace weighs it across seats: a
// race that takes two turns or more at a seat hitHard reports counts one
// turn slower, so an as-fast race at another seat goes first. A race is
// never a kill this turn (planRace runs only without one), so no kill is
// passed up.
func (p *Policy) spreadRaceKey(st *state, plan *racePlan) swingKey {
	k := plan.key
	if k.turns >= 2 && p.hitHard(st, plan.target) {
		k.turns++
	}
	if k.turns >= 2 && p.raceFarBehind(st, plan.target) {
		k.behind = 1
	}
	return k
}

// raceFarBehind reports whether a two-turn race at def gives way to an
// as-fast race elsewhere for being at a seat far behind the table
// (Config.SpreadFarBehindRaces, #7943, pile4): a point of damage there
// is worth chipFarBehind or less (chipScale), as the attrition plan's
// chips are left to the price there (chipLeftToPrice). pile4's
// attack-choice measure (pressure_choice.go, 576 split-B games) found
// the two-turn race the largest source, after the attrition chips, of
// attackers at the seat with the fewest blockers past what any seat on
// its board drew. Of two races that end as soon, spend as few free kills
// and are as sturdy (swingKey's turns, fragile and lost), the one at a
// seat nearer the table's lead goes first (swingKey.behind), before the
// sure damage decides. A surer or faster race at the seat far behind
// still wins, the only race is still sent, so no kill next turn is
// passed up, and a kill this turn never reaches planRace.
//
// Only with three or more live opponents: the pile-on is a four-seat
// table's, where two other seats can take the same race at the seat far
// behind. With two opponents the sure damage decides as before
// (race_sturdy_test.go's judged-6574b032-1382-s1 and #6609's
// TestRaceGoesAtTheSeatItConnectsWith want the open seat there).
func (p *Policy) raceFarBehind(st *state, def string) bool {
	if !p.cfg.SpreadFarBehindRaces || p.chipScale(st, def) > chipFarBehind {
		return false
	}
	live := 0
	for _, o := range st.opps {
		if o.Life > 0 && !o.Eliminated {
			live++
		}
	}
	return live >= 3
}

// spreadSkips reports whether the race and attrition plans start no new
// line at def (Config.SpreadSkipsPlans): it was hit hard this round.
func (p *Policy) spreadSkips(st *state, def string) bool {
	return p.cfg.SpreadSkipsPlans && p.hitHard(st, def)
}

// spreadsChips reports whether an attrition step is a chip
// (Config.SpreadAttritionChips, #7943): it trades nothing (no creature
// dies on either side) and starts no line already under way. pile3's
// decision logs (96 four-seat games, develop fbb733bd6) found nearly
// every attrition line at the seat with the fewest blockers was such a
// chip, "0 of mine for 0 of theirs and 10 sure now", sent there because
// openSeatsFirst tries an open seat first. In rounds where no seat fell,
// the attrition plan was the largest source of attackers past an even
// split at that seat, while the per-attacker price, which weighs the
// seat's threat, sent fewer there than an even split.
func (p *Policy) spreadsChips(committed []*protocol.CardView, step *attritionStep) bool {
	return p.cfg.SpreadAttritionChips && len(committed) == 0 && step.x.mine == 0 && step.x.theirs == 0
}

// chipScale is what a point of a chip's damage is worth at def: the
// threat scale (ThreatWeightedAttacks) times this round's spread
// (spreadScale), as the per-attacker price weighs a point there.
func (p *Policy) chipScale(st *state, def string) float64 {
	scale := p.spreadScale(st, def)
	if p.cfg.ThreatWeightedAttacks {
		scale *= st.threatDamageScale(def)
	}
	return scale
}

// chipLeftToPrice reports whether the attrition plan sends nothing when
// its first line is a chip at def, leaving the attackers to the
// per-attacker price, which sends each where it is worth most (the
// open-seat rules included), or keeps it home: def is far
// behind the table (a point of damage there is worth chipFarBehind or
// less, chipScale), and no attacker in the swing has a trigger of its
// own on hitting a player, which the chip's sure damage leaves unpriced (#7351's Yuriko,
// judged-02a5dffd-1664-s1). A seat merely trailing keeps its chip: at
// 0.66 and 0.79 the judged suite still wants the free damage at the
// open seat (judged-7e6d0215-503-s2, judged-322a3ea8-997-s3).
func (p *Policy) chipLeftToPrice(st *state, def string, step *attritionStep) bool {
	if step.x.sure <= 0 || p.chipScale(st, def) > chipFarBehind {
		return false
	}
	for _, c := range step.swing {
		if swingHitTrigger(c) {
			return false
		}
	}
	return true
}

// chipFarBehind is the threat-and-spread scale at or below which a chip
// is left to the per-attacker price: half a level seat's, the floor
// threatDamageScale had before #8030 widened it.
const chipFarBehind = 0.5

// swingHitTrigger reports whether c has a "deals combat damage to a
// player" trigger of its own (as hitTriggerValue reads one), a Ninja's
// included.
func swingHitTrigger(c *protocol.CardView) bool {
	if hitTriggers(c) > 0 {
		return true
	}
	for _, r := range c.AbilityRows {
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "combat_damage_to_player" {
			return true
		}
	}
	return false
}
