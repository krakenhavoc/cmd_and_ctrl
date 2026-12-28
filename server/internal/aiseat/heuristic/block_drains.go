package heuristic

// block_drains.go is Config.BlockLifeGainDrains (#6791): before a block
// calls a combat survivable, it counts the life the attacking seats'
// lifelink drains take from the bot.
//
// In #6791's window Dn-9027 (seq 2040, turn 13) the bot, at 53 life with
// 24 Warrior tokens, stopped chumping against ten attackers: 44 power
// unblocked left it on 9, so no block was "desperate". The attackers had
// lifelink and their seat had Marauding Blight-Priest ("Whenever you
// gain life, each opponent loses 1 life"): each lifelinked creature's
// damage is its own life-gain event, and each one cost the bot a point
// more, whatever it blocked. It died from 53.
//
// With the switch on, each opposing triggered row that declares
// Purpose.Fires "life_gain" and LoseLifeEachOpponent N takes N from the
// bot per life-gain event its controller's attackers make this combat:
// one per attacking lifelink creature with power, two with double
// strike, at any defender and blocked or not, because a blocked
// lifelinker still gains its controller the damage it deals to its
// blockers. That life comes off the bot's life before the block decides
// whether the combat leaves it at BlockChumpLife or within the next
// attack.
//
// Config.BlockTargetDrains adds the "target opponent loses that much
// life" rows (Purpose.Fires "life_gain" with LoseLifeThatMuch: Vito,
// Thorn of the Dusk Rose, Sanguine Bond, Exquisite Blood). Each row
// takes as much as each lifelinker deals, its whole combat power at any
// defender (CR 702.15b), twice with double strike. Its controller picks
// the opponent, so the bot counts it only when it is the one it must
// pick: when the bot is that seat's only live opponent, or when the
// drain on top of the combat's damage would kill the bot (the seat
// takes the kill). drainKills reports the second case.
//
// Not counted: a lifelinker that dies to a first striker before it
// deals damage, and life gained other ways.

// combatLifeGainDrains is the life the bot loses this combat to the
// opposing life-gain drain rows its attackers' lifelink fires. sure is
// what it loses whatever its controller picks: the "each opponent
// loses N" rows, and the "target opponent loses that much" rows of a
// seat whose only live opponent is the bot. picked is what the other
// "that much" rows take if their controller picks the bot.
func (p *Policy) combatLifeGainDrains(st *state) (sure, picked int) {
	if !p.cfg.BlockLifeGainDrains || st.view == nil || (st.myEval != nil && st.myEval.CantLoseLife) {
		return 0, 0
	}
	perEvent := map[string]int{}
	thatMuch := map[string]int{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if st.sameLife(c.Controller, st.me) || c.Unimplemented {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "life_gain" {
				continue
			}
			if r.Purpose.LoseLifeEachOpponent > 0 {
				perEvent[c.Controller] += r.Purpose.LoseLifeEachOpponent * st.eachLossOn(st.me, false)
			}
			if r.Purpose.LoseLifeThatMuch && p.cfg.BlockTargetDrains {
				thatMuch[c.Controller]++
			}
		}
	}
	if len(perEvent) == 0 && len(thatMuch) == 0 {
		return 0, 0
	}
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		n, k := perEvent[a.Controller], thatMuch[a.Controller]
		if (n == 0 && k == 0) || a.AttackingTarget == "" || !isCreature(a) || !hasKeyword(a, "lifelink") || combatPower(a) <= 0 {
			continue
		}
		events := 1
		if hasKeyword(a, "double_strike") || hasKeyword(a, "double strike") {
			events = 2
		}
		sure += n * events
		if k == 0 {
			continue
		}
		if onlyOpponentIsMe(st, a.Controller) {
			sure += k * lifelinkDealt(a)
		} else {
			picked += k * lifelinkDealt(a)
		}
	}
	return sure, picked
}

// onlyOpponentIsMe reports whether the bot is seat's only live
// opponent.
func onlyOpponentIsMe(st *state, seat string) bool {
	for id, e := range st.evals {
		// #9573: a drain at the teammate is off the bot's life, and seat's
		// teammate is no opponent.
		if st.sameLife(id, st.me) || (st.readsTeamLife(st.me) && st.sameTeam(id, seat)) {
			continue
		}
		if id != seat && e != nil && !e.Eliminated {
			return false
		}
	}
	return true
}
