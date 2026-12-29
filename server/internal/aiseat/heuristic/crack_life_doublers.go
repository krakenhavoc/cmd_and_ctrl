package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// crack_life_doublers.go is Config.CrackBackLifeDoublers (#10114, look29):
// the crack-back reads an opponent's swing at the life it costs the bot
// on that opponent's own turn.
//
// The crack-back (crackSwingOf, crackBackRead's weights, raceCrack)
// counted each attacker's combat damage once. Two kinds of permanent make
// it cost more, and the bot read both on its own swings only:
//
//   - An own-turn life doubler. Bloodletter of Aclazotz's "If an opponent
//     would lose life during your turn, they lose twice that much life
//     instead" declares DamageBonus{Times: 2, OpponentsLifeOnOwnTurn}
//     (#7841). ampsOf hands it out only while its controller is the
//     active player, and the crack-back is read on the bot's turn, so it
//     never applied. The crack-back is that opponent's turn by definition.
//   - Lifelink into a gain-drain. Vito, Thorn of the Dusk Rose and
//     Sanguine Bond's "whenever you gain life, target opponent loses that
//     much life" (LoseLifeThatMuch) make each point an opposing lifelink
//     attacker deals cost the bot a second point, once per such row. The
//     crack-back has every opponent swing at the bot, so it is the target.
//
// In look29's seed 2929302 (round 11) blc-squirreled-away on 11 read
// mardu-vampires' fliers as 9 through, no kill; under Bloodletter they
// were 18, and it died to them.
//
// The life part of a swing (not poison, not a commander's 21) is
// multiplied: the drain on the unblocked lifelinkers' hits is added
// first, since the drain is life lost in that turn too, then the
// doublers apply to the whole. A blocked lifelinker's drain is not
// counted, nor is an opponent that can't gain life.

// crackLifeTimes is the product of ctrl's declared own-turn life
// doublers, 1 with the switch off or none in play.
func (st *state) crackLifeTimes(ctrl string) int {
	if st == nil || !st.crackLifeX || st.view == nil || ctrl == st.me {
		return 1
	}
	times := 1
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != ctrl || c.Unimplemented || c.Purpose == nil || c.Purpose.DamageBonus == nil {
			continue
		}
		if a := c.Purpose.DamageBonus; a.OpponentsLifeOnOwnTurn && a.Times >= 2 && times < 64 {
			times *= a.Times
		}
	}
	return times
}

// drainRowsOf is how many times one point of life ctrl gains is lost
// again by an opponent: its declared LoseLifeThatMuch rows (drainRows is
// the bot's own).
func (st *state) drainRowsOf(ctrl string) int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		src := &st.view.Battlefield.Cards[i]
		if src.Controller != ctrl || src.Unimplemented {
			continue
		}
		for _, r := range src.AbilityRows {
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.LoseLifeThatMuch {
				n++
			}
		}
	}
	return n
}

// crackDrains is how many drain rows a's lifelink hit at the bot feeds:
// 0 with the switch off, without lifelink, or when a's controller can't
// gain life.
func (st *state) crackDrains(a *protocol.CardView) int {
	if st == nil || !st.crackLifeX || a == nil || a.Controller == st.me || !hasKeyword(a, "lifelink") || hasKeyword(a, "infect") {
		return 0
	}
	for i := range st.view.Seats {
		if s := &st.view.Seats[i]; s.ID == a.Controller && (s.CantGainLife || s.LifeTotalLocked) {
			return 0
		}
	}
	return st.drainRowsOf(a.Controller)
}

// crackHitTimes is what one point of a's combat damage to the bot costs
// it in life on a's controller's turn: (1 + its drains) × the doublers.
func (st *state) crackHitTimes(a *protocol.CardView) int {
	if st == nil || !st.crackLifeX || a == nil {
		return 1
	}
	return (1 + st.crackDrains(a)) * st.crackLifeTimes(a.Controller)
}

// crackLifeLoss is one swing's life loss lost, read from the unblocked
// attackers, under their controllers' drains and doublers. lost may be
// below the unblocked attackers' hits (a gang block absorbs a trampler),
// so a lifelinker's drain is counted on at most what is left of it.
func (st *state) crackLifeLoss(unblocked []*protocol.CardView, lost int) int {
	if st == nil || !st.crackLifeX || lost <= 0 || len(unblocked) == 0 {
		return lost
	}
	drained, times := 0, 1
	for _, a := range unblocked {
		if hasKeyword(a, "infect") {
			continue
		}
		drained += st.threatHit(a) * st.crackDrains(a)
		times = max(times, st.crackLifeTimes(a.Controller))
	}
	drained = min(drained, lost*maxDrainRows(st, unblocked))
	return (lost + drained) * times
}

// maxDrainRows bounds crackLifeLoss's drain: lost times the most drain
// rows any attacker's controller has.
func maxDrainRows(st *state, unblocked []*protocol.CardView) int {
	n := 0
	for _, a := range unblocked {
		n = max(n, st.crackDrains(a))
	}
	return n
}

// raceCrackPower is crackBackPower under Config.CrackBackLifeDoublers:
// each unblocked attacker's power times crackHitTimes.
func raceCrackPower(st *state, attackers, blockers []*protocol.CardView) int {
	if !st.crackLifeX {
		return crackBackPower(st, attackers, blockers)
	}
	_, stoppedBy := matchBlocks(st.menaceBlocks, attackers, blockers, func(a, b *protocol.CardView) bool {
		return crackBackBlocks(st, a, b)
	})
	through := 0
	for i, a := range attackers {
		if stoppedBy[i] < 0 {
			through += combatPower(a) * st.crackHitTimes(a)
		}
	}
	return through
}
