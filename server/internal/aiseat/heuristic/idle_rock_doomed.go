package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// idle_rock_doomed.go is #7632's Config.IdleRockSurvivesEntry: a mana
// creature that dies as it enters is no idle rock.
//
// idleRock (rocknow.go) casts a mana source priced below passing because its
// mana is never worthless. A creature that dies as it enters makes none. In
// judged-052c330a-1621-s3 an opponent's Elesh Norn, Grand Cenobite gives the
// bot's creatures -2/-2 and the bot holds Llanowar Elves. Only the mana kept
// for two instants it could not pay for held the Elves back, and
// IdleRockKeepsPayable (idle_rock_payable.go) stopped keeping it.
//
// With the switch on, a creature is not an idle rock when the bot's own
// entering damage kills it (doomedCastBody, #7461), or when the static
// shrinks on the battlefield leave it no toughness. Such a card declares its
// shrink as Purpose.OpponentsCreaturesShrink (#7150: Elesh Norn, Ethereal
// Absolution) or as a minus sweep (Night of Souls' Betrayal). The cast's
// ordinary price is unchanged.

// enteringShrink is the toughness the static shrinks on the battlefield
// take off a creature entering under the bot's control. A card that
// declares both fields is counted once.
func (st *state) enteringShrink() int {
	n := 0
	for _, c := range st.bfCards() {
		if c.Controller != st.me && c.Purpose != nil && c.Purpose.OpponentsCreaturesShrink > 0 {
			n += c.Purpose.OpponentsCreaturesShrink
			continue
		}
		if s := standingShrink(c); s != nil && !(s.OpponentsOnly && c.Controller == st.me) {
			n += s.Amount
		}
	}
	return n
}

// standingShrink is c's declared minus sweep over every creature when it
// comes from a static row, nil otherwise. A card with a triggered row may
// declare its enters effect instead (Massacre Wurm), so it is not read.
func standingShrink(c *protocol.CardView) *protocol.SweepView {
	if c.Purpose == nil || c.Purpose.Sweep == nil {
		return nil
	}
	s := c.Purpose.Sweep
	if s.How != "minus" || s.Matches != "creatures" || s.Partial || s.Amount <= 0 {
		return nil
	}
	static := false
	for _, r := range c.AbilityRows {
		switch r.Kind {
		case "static":
			static = true
		case "triggered":
			return nil
		}
	}
	if !static {
		return nil
	}
	return s
}

// idleRockDies reports whether card, a mana source the bot casts under cp, is
// a creature that dies as it enters.
func (p *Policy) idleRockDies(st *state, card *protocol.CardView, cp castParams) bool {
	if !p.cfg.IdleRockSurvivesEntry || card == nil || !isCreature(card) {
		return false
	}
	if p.doomedCastBody(st, card, cp) {
		return true
	}
	shrink := st.enteringShrink()
	return shrink > 0 && enteringToughness(st, card, cp.XValue) <= shrink
}
