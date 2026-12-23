package game

import "github.com/google/uuid"

// autotap_stranded_colour.go — tap21: the colours a costed source owes
// (#7473), for manaLeftAfter and strandsCosted, and the costed plans with
// a first-found filter left out (#7247), for unstrandCostedLocked
// (autotap_stranded.go).

// colourFundable reports whether the sources a plan leaves untapped
// (every candidate not in `in`) could make the colours costed source
// `s` owes, one pip from each permanent (tap21). manaLeftAfter counts a
// costed source's mana by amount, so Apprentice Wizard ({U}, {T}: add
// {C}{C}{C}) read as funded by a Swamp: Sarkhan the Mad {3}{B}{R} tapped
// both Islands and left the Swamp, and the Wizard's three mana with it
// (seed 7520705 r6). A pip is met by an ordinary source left, or by a
// costed source left whose own cost prints no colour (a Signet, an
// Odyssey filter), since the mana the count already reserves funds that.
// A Phyrexian, snow, legendary or numeric-alternative pip is not read
// here: the count alone answers, as before.
func colourFundable(s tapSource, in map[uuid.UUID]bool, ordinary, costed []tapSource) bool {
	req := s.Cost.Required
	if len(req) == 0 {
		return true
	}
	for _, r := range req {
		if r.Phyrexian || r.Snow || r.Legendary || r.HasNumericAlt || len(r.Options) == 0 {
			return true
		}
	}
	makes := map[uuid.UUID]map[string]bool{}
	var order []uuid.UUID
	add := func(c tapSource) {
		if c.CardID == s.CardID || in[c.CardID] || c.Doomed || c.Restricted {
			return
		}
		m := makes[c.CardID]
		if m == nil {
			m = map[string]bool{}
			makes[c.CardID] = m
			order = append(order, c.CardID)
		}
		for _, slot := range c.Slots {
			for _, o := range slot.Options {
				m[o] = true
			}
		}
	}
	for _, c := range ordinary {
		add(c)
	}
	for _, c := range costed {
		if len(c.Cost.Required) == 0 {
			add(c)
		}
	}
	// One permanent per pip: a small bipartite matching (augmenting
	// paths), pips on one side and the permanents left on the other.
	owner := map[uuid.UUID]int{}
	var try func(i int, seen map[uuid.UUID]bool) bool
	try = func(i int, seen map[uuid.UUID]bool) bool {
		for _, id := range order {
			if seen[id] || !meetsPip(makes[id], req[i]) {
				continue
			}
			seen[id] = true
			if j, taken := owner[id]; !taken || try(j, seen) {
				owner[id] = i
				return true
			}
		}
		return false
	}
	for i := range req {
		if !try(i, map[uuid.UUID]bool{}) {
			return false
		}
	}
	return true
}

// meetsPip reports whether a source making `makes` pays pip `r`.
func meetsPip(makes map[string]bool, r ColorRequirement) bool {
	for _, o := range r.Options {
		if makes[o] {
			return true
		}
	}
	return false
}

// otherCostedPlansLocked is the costed planner's plans for `cost` with
// one costed source `cplan` books left out, once per such permanent,
// when another costed source `cplan` does not tap is left to stand in.
// A caller's named source is never left out. At most heldSearchCap.
//
// Caller must hold g.mu.
func (g *Game) otherCostedPlansLocked(p *Player, cplan tapPlan, costed []tapSource, cost ParsedCost, xValue int, excluded map[uuid.UUID]bool, wish *autoTapWish, filter func(tapSource) bool) []tapPlan {
	in := make(map[uuid.UUID]bool, len(cplan))
	for _, e := range cplan {
		in[e.CardID] = true
	}
	booked := map[uuid.UUID]bool{}
	other := false
	for _, s := range costed {
		switch {
		case !in[s.CardID]:
			other = other || !s.Doomed
		case cplan.books(s):
			booked[s.CardID] = true
		}
	}
	if !other {
		return nil
	}
	var out []tapPlan
	done := map[uuid.UUID]bool{}
	for _, e := range cplan {
		if !booked[e.CardID] || done[e.CardID] || len(done) >= heldSearchCap {
			continue
		}
		if _, named := excluded[e.CardID]; named {
			continue
		}
		done[e.CardID] = true
		ex := make(map[uuid.UUID]bool, len(excluded)+1)
		for id, full := range excluded {
			ex[id] = full
		}
		ex[e.CardID] = true
		if alt, ok := g.autoTapCostedKeepingLocked(p, cost, xValue, ex, wish, filter); ok {
			out = append(out, alt)
		}
	}
	return out
}

// books reports whether `plan` books costed source `s`'s ability.
func (plan tapPlan) books(s tapSource) bool {
	for _, e := range plan {
		if e.CardID == s.CardID && e.Ref == s.Ref {
			return true
		}
	}
	return false
}
