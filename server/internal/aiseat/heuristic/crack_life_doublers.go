package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// crack_life_doublers.go is #10114's Config.CrackBackLifeDoublers (look29,
// round 11).
//
// The crack-back (crackSwingOf, raceCrack) is each opponent's swing at the
// bot on its next turn, read on the bot's turn. It counted each attacker's
// combat damage once. Two kinds of permanent make that damage cost more,
// and the bot read both on its own swings only:
//
//   - Bloodletter of Aclazotz's "if an opponent would lose life during
//     your turn, they lose twice that much life instead" (DamageBonus
//     Times 2, OpponentsLifeOnOwnTurn, #7841). ampsOf hands it out only
//     while its controller is the active player, so on the bot's turn the
//     crack-back never saw it. The opponent's swing is its own turn.
//   - Lifelink into a gain-drain: Vito, Thorn of the Dusk Rose and
//     Sanguine Bond ("whenever you gain life, target opponent loses that
//     much life", LoseLifeThatMuch). Each point a lifelink attacker deals,
//     to the bot or to a blocker, is a point of life gained and so a
//     point the drain can take from the bot (CR 702.15b). The crack-back
//     already has every opponent swing at the bot, and reads the drain's
//     target the same way.
//
// Seed 2929302, round 11 (seq 2100): mardu-vampires' fliers read "lost
// 9 < 11, 0 killers" under its Bloodletter; doubled they are 18, a kill.
//
// With the switch on, an opposing seat's swing costs the bot what its
// unblocked damage and its lifelink drain cost, times that seat's
// own-turn life doublers: in each swing's kill read (crackSwingOf, and
// so the killers count), in the race's crack-back (raceCrack), and in
// each attacker's weight (crackLifeWeight), which the crack-back's eq,
// the attack's keepValue, prices. The blocks are still read at the
// printed damage, as lethalCombatWith reads the bot's own (life_amps.go).
// In the window above a 4/4 flier the bot would send at 14 life stays
// home to block. Off (BaselineConfig,
// `heuristic-without:CrackBackLifeDoublers`) each point is one.

// crackAmps is, for each opposing seat, its own-turn life factor and its
// declared gain-drain rows. Nil with the switch off or nothing to read.
func (st *state) crackAmps() (times, rows map[string]int) {
	if st == nil || !st.crackLifeAmps || st.view == nil {
		return nil, nil
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me || c.Unimplemented || st.mate(c.Controller) {
			continue
		}
		if b := lifeDoubler(c); b > 1 {
			if times == nil {
				times = map[string]int{}
			}
			times[c.Controller] = min(max(times[c.Controller], 1)*b, 64)
		}
		for _, r := range c.AbilityRows {
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.LoseLifeThatMuch {
				if rows == nil {
					rows = map[string]int{}
				}
				rows[c.Controller]++
			}
		}
	}
	return times, rows
}

// crackLifeAmp is what an opposing swing of theirs costs the bot beyond
// its unblocked damage: the factor that damage is multiplied by (its
// controllers' own-turn life doublers) and the drained life its lifelink
// attackers add before that factor. 1, 0 with the switch off or no such
// permanent.
func (st *state) crackLifeAmp(theirs []*protocol.CardView) (times, drain int) {
	tm, rows := st.crackAmps()
	times = 1
	if tm == nil && rows == nil {
		return 1, 0
	}
	seen := map[string]bool{}
	for _, a := range theirs {
		if t := tm[a.Controller]; t > 1 && !seen[a.Controller] {
			seen[a.Controller] = true
			times = min(times*t, 64)
		}
		if n := rows[a.Controller]; n > 0 && hasKeyword(a, "lifelink") {
			drain += n * lifelinkDealt(a)
		}
	}
	return times, drain
}

// crackLifeWeight is the crack-back's attacker weight with each
// non-infect attacker's hit and drain multiplied by its controller's
// own-turn life factor: the eq the attack's keepValue prices.
func (st *state) crackLifeWeight(weight func(*protocol.CardView) float64) func(*protocol.CardView) float64 {
	tm, rows := st.crackAmps()
	if tm == nil && rows == nil {
		return weight
	}
	return func(a *protocol.CardView) float64 {
		w := weight(a)
		if hasKeyword(a, "infect") || (st.myEval != nil && st.myEval.CantLoseLife) {
			return w
		}
		t := max(tm[a.Controller], 1)
		drain := 0
		if hasKeyword(a, "lifelink") {
			drain = rows[a.Controller] * lifelinkDealt(a)
		}
		return w + float64(st.threatHit(a)*(t-1)+drain*t)
	}
}

// lifeDoubler is the factor c's own-turn life bonus multiplies an
// opponent's life loss by during its controller's turn, 1 when it has
// none.
func lifeDoubler(c *protocol.CardView) int {
	if c.Purpose == nil || c.Purpose.DamageBonus == nil {
		return 1
	}
	if b := c.Purpose.DamageBonus; b.OpponentsLifeOnOwnTurn && b.Times >= 2 {
		return b.Times
	}
	return 1
}

// crackLife is the life the crack-back's printed damage must reach to
// end a bot on life once times and drain are applied: lost*times +
// drain*times >= life exactly when lost >= crackLife.
func crackLife(life, times, drain int) int {
	if times <= 1 && drain <= 0 {
		return life
	}
	rest := life - drain*times
	if rest <= 0 {
		return 0
	}
	return (rest + times - 1) / times
}
