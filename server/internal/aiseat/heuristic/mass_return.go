package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// mass_return.go is Config.PriceMassReturns (#6923): Living Death priced
// by what comes back to whom.
//
// Living Death (each player exiles the creature cards from their
// graveyard, sacrifices every creature, then returns the exiled cards)
// had no declared purpose and was cast at a flat 1.80. In #3615's round
// 13 lost games (A 13012 sw round 7) the bot cast it right after Day of
// Judgment had filled an opponent's graveyard: six of that seat's
// creatures came back into Purphoros and Witty Roastmaster, and the
// entries' damage killed the bot and its teammate in one resolution.
//
// The card now declares a Sweep that sacrifices every creature (priced
// as any sweep: each board's loss, wipe_reserve.go, and #6712's death
// drains) and ReturnsGraveyardCreatures. With the switch on, the cast
// adds massReturnValue: each seat's board grows by the creature cards in
// its graveyard, as ScoreEval reads the change, and the bot pays
// LifeCostValue of the damage the opponents' declared creature_enters
// payoffs deal it as their creatures come back: a payoff that survives
// the sacrifice (a noncreature Purphoros) sees every one of its
// controller's returns, and a returning payoff (Witty Roastmaster) every
// other one, since they enter together (CR 603.6a). A loss that is the
// bot's life refuses the cast.

// returnsGraveyardCreatures reports whether c declares Living Death's
// return.
func returnsGraveyardCreatures(c *protocol.CardView) bool {
	return c != nil && !c.Unimplemented && c.Purpose != nil && c.Purpose.ReturnsGraveyardCreatures
}

// enterDamage is what one creature entering under its controller deals
// each opponent through c's declared creature_enters payoff rows.
func enterDamage(c *protocol.CardView) int {
	if c == nil || c.Unimplemented {
		return 0
	}
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.CreatureEnterPayoff != nil {
			n += r.Purpose.CreatureEnterPayoff.DamageEachOpponent
		}
	}
	return n
}

// returningEnterDamage is enterDamage for a graveyard card, which
// carried no ability rows on the wire before #6699: its own rows when it has them,
// else what a card of its name declared when the policy last saw its
// rows this game (Config.RememberEnterPayoffs, #6923). A card never seen
// outside a graveyard or a library (milled, discarded from an unseen
// hand) still counts nothing.
func (st *state) returningEnterDamage(c *protocol.CardView) int {
	if c == nil || len(c.AbilityRows) > 0 {
		return enterDamage(c)
	}
	return st.enterSeen[c.Name]
}

// noteEnterPayoffs records the creature_enters damage of every card
// whose rows this decision shows (the battlefield, the bot's hand, the
// stack), by name, for the game and seat (Config.RememberEnterPayoffs).
// Called with p.mu held. The map is replaced, never written in place,
// so a state that holds the old one keeps reading it safely.
func (p *Policy) noteEnterPayoffs(st *state) {
	if !p.cfg.PriceMassReturns || !p.cfg.RememberEnterPayoffs || st.view == nil {
		return
	}
	game := st.view.ID + "/" + st.me
	if game != p.enterGame {
		// Another game or seat on a reused policy.
		p.enterGame, p.enterSeen = game, nil
	}
	var next map[string]int
	note := func(c *protocol.CardView) {
		if c == nil || c.Name == "" || len(c.AbilityRows) == 0 {
			return
		}
		d := enterDamage(c)
		if d <= 0 || p.enterSeen[c.Name] == d {
			return
		}
		if next == nil {
			next = make(map[string]int, len(p.enterSeen)+1)
			for k, v := range p.enterSeen {
				next[k] = v
			}
		}
		next[c.Name] = d
	}
	v := st.view
	for i := range v.Battlefield.Cards {
		note(&v.Battlefield.Cards[i])
	}
	for i := range v.Stack.Cards {
		note(&v.Stack.Cards[i])
	}
	for i := range v.Seats {
		for j := range v.Seats[i].Hand.Cards {
			note(&v.Seats[i].Hand.Cards[j])
		}
	}
	if next != nil {
		p.enterSeen = next
	}
	st.enterSeen = p.enterSeen
}

// massReturnLoss is the damage the opponents' creature_enters payoffs
// deal the bot when every seat's graveyard creatures return.
func (st *state) massReturnLoss() int {
	if st.view == nil {
		return 0
	}
	loss := 0
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID == st.me || s.Eliminated {
			continue
		}
		var back []*protocol.CardView
		for j := range s.Graveyard.Cards {
			if c := &s.Graveyard.Cards[j]; isCreature(c) {
				back = append(back, c)
			}
		}
		n := len(back)
		if n == 0 {
			continue
		}
		for j := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[j]
			if c.Controller == s.ID && !isCreature(c) {
				loss += enterDamage(c) * n
			}
		}
		for _, c := range back {
			loss += st.returningEnterDamage(c) * (n - 1)
		}
	}
	return loss
}

// massReturnValue is what the returns are worth to the bot: each seat's
// board grown by its graveyard creatures, less the life the opponents'
// entry payoffs take. refuse is set when that is the bot's life.
func (p *Policy) massReturnValue(st *state, c *protocol.CardView) (v float64, refuse bool) {
	if !p.cfg.PriceMassReturns || !returnsGraveyardCreatures(c) || st.view == nil || st.evals[st.me] == nil {
		return 0, false
	}
	gain := map[string]float64{}
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		for j := range s.Graveyard.Cards {
			if g := &s.Graveyard.Cards[j]; isCreature(g) && g.InstanceID != c.InstanceID {
				gain[s.ID] += st.w.CreatureValue(g)
			}
		}
	}
	after := make(map[string]*SeatEval, len(st.evals))
	for id, e := range st.evals {
		if g := gain[id]; g != 0 && !e.Eliminated {
			cp := *e
			cp.Board += g
			cp.Strength += g
			e = &cp
		}
		after[id] = e
	}
	v = st.w.ScoreEval(after, st.me) - st.w.ScoreEval(st.evals, st.me)
	if loss := st.massReturnLoss(); loss > 0 {
		life := st.myLife()
		if life-loss < p.cfg.LifeFloor {
			return 0, true
		}
		v -= st.w.LifeCostValue(life, loss)
	}
	return v, false
}
