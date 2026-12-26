package heuristic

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
	if !ok || mine <= 0 {
		return 0
	}
	var sum float64
	n := 0
	for _, o := range st.opps {
		if o.ID == def {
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
	c := p.spreadBehind(st, def)
	if x <= 0 && c <= 0 {
		return 1
	}
	return max(1-p.cfg.SpreadWeight*x-p.cfg.SpreadCumWeight*c, p.cfg.SpreadFloor)
}

// spreadBehind is how far seat def's life is below the average life of
// the bot's other live opponents (Config.SpreadCumulative): the harm
// the table has done it over every round so far, not only this one. 0
// with the knob off, with one opponent, or when def is not behind.
func (p *Policy) spreadBehind(st *state, def string) float64 {
	if !p.cfg.SpreadAttacks || !p.cfg.SpreadCumulative || st.view == nil || len(st.opps) < 2 {
		return 0
	}
	s := st.seatByID(def)
	if s == nil {
		return 0
	}
	var sum float64
	n := 0
	for _, o := range st.opps {
		if o.ID == def {
			continue
		}
		if os := st.seatByID(o.ID); os != nil {
			sum += float64(os.Life)
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return max(sum/float64(n)-float64(s.Life), 0)
}

// hitHard reports whether def has lost SpreadHardHit or more life past
// the other opponents' average this round: no open door for the
// open-seat rules.
func (p *Policy) hitHard(st *state, def string) bool {
	if p.cfg.SpreadHardHit > 0 && p.spreadExcess(st, def) >= float64(p.cfg.SpreadHardHit) {
		return true
	}
	return p.cfg.SpreadCumHardHit > 0 && p.spreadBehind(st, def) >= float64(p.cfg.SpreadCumHardHit)
}

// hitHardLast moves the seats hitHard reports behind the rest, each
// group in the order given: the attrition plan, which takes the first
// seat with a line, tries a seat the table already hit hard only when
// no other seat has one.
func (p *Policy) hitHardLast(st *state, order []*SeatEval) []*SeatEval {
	if (p.cfg.SpreadHardHit <= 0 && p.cfg.SpreadCumHardHit <= 0) || !p.cfg.SpreadAttacks {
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
	return k
}

// spreadSkips reports whether the race and attrition plans start no new
// line at def (Config.SpreadSkipsPlans): it was hit hard this round.
func (p *Policy) spreadSkips(st *state, def string) bool {
	return p.cfg.SpreadSkipsPlans && p.hitHard(st, def)
}
