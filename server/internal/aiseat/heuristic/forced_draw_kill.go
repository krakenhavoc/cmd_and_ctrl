package heuristic

// forced_draw_kill.go is Config.ForcedDrawKills (#6610): the life an
// opponent loses to draw punishers when the bot makes it draw.
//
// judged-a0655c2f-1574-s0 (#3615 judged50): the opponent on 4 controlled
// Spiteful Visions ("whenever a player draws a card, this enchantment
// deals 1 damage to that player") and the bot could cast Blood Pact
// ("target player draws two cards and loses 2 life") for 3 of its 5
// mana, exactly lethal. The kill search counted the 2 life and cast
// Commit at a 1/1. Visions now declares its row (Fires opponent_draw,
// DrawerLosesLife 1, DrawerAnyPlayer), as Underworld Dreams, Nekusar and
// Sheoldred already did, and a cast that makes an opponent draw counts
// that life in its line.
//
// Commit was itself part of a kill: it takes the seat's one untapped
// blocker away and the attack finishes it with 3 to spare. Blood Pact
// needs no attack, costs one mana less and leaves the attackers for the
// other seat, so among lines that kill as many seats the search now takes
// one whose cards do it alone first (Config.SpellKillFirst, betterLine).
// No blocker, fog or removal of an attacker undoes it.
//
// The draw count is low: no more draws than the seat's draw limit and library
// allow, one firing for a once-each-turn row, and nothing for a seat no
// damage reaches, since a row does not say whether it deals damage or
// drains life. It does not see a replaced draw (a dredge the opponent
// chooses), which the wire does not show.

// forcedDrawLoss is the life seat loses to the punishers on the
// battlefield as it draws n cards.
func (p *Policy) forcedDrawLoss(st *state, seat string, n int) int {
	e := st.evals[seat]
	if !p.cfg.ForcedDrawKills || n <= 0 || seat == st.me || e == nil || e.NoDamage || e.CantLoseLife {
		return 0
	}
	for i := range st.view.Seats {
		if s := &st.view.Seats[i]; s.ID == seat {
			n = min(n, s.Library.Count)
			if s.DrawLimit != nil {
				n = min(n, s.DrawLimit.Left)
			}
		}
	}
	if n <= 0 {
		return 0
	}
	loss := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Unimplemented {
			continue
		}
		for j := range c.AbilityRows {
			r := &c.AbilityRows[j]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil || pp.Fires != "opponent_draw" || pp.DrawerLosesLife <= 0 ||
				(c.Controller == seat && !pp.DrawerAnyPlayer) {
				continue
			}
			if pp.OncePerTurn {
				loss += pp.DrawerLosesLife
			} else {
				loss += n * pp.DrawerLosesLife
			}
		}
	}
	return loss
}
