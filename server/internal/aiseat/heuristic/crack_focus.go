package heuristic

import (
	"math/bits"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_focus.go is #8135's Config.CrackBackFocus: a lethal crack-back is
// priced by the chance the opponents that swing at the bot kill it, each
// opponent weighed by the chance it swings at the bot.
//
// crackCost charged CrackBackDeath for each opponent whose swing alone
// kills, at 1/len(opps) each, as if every opponent picked its target at
// random and no two ever swung at the same seat. In the bot103 audit (32
// four-seat games, develop a3a4617b7, seeds 10300100–10300407) that held
// where it assumes: an opponent that attacked anyone hit a seat that was
// not the lowest at 0.32. But the lowest-life seat was hit at 0.49, a
// seat the bot had just attacked swung back at it at 0.48, and both at
// 0.62 (four seats alive; with three alive, 0.58 and 0.59 against 0.5).
// And the eliminations were dogpiles: 13 of the 17 attackers eliminated
// before their next untap were the lowest seat or were finished by the
// seat they had attacked, and in most no one seat could kill alone.
// Dragonlord Ojutai at 29 life swung for 5, and two seats' swings took
// exactly 29.
//
// With the switch on, keepValue and swingHomeCost charge CrackBackDeath
// times the chance that a set of at most crackGangMax opponents swings at
// the bot and their swings (each against the bot's whole home, since
// blocking taps nothing) add up to its life or its poison budget, or one
// of them holds a lethal commander. Opponent o's chance starts at
// 1/len(opps) and moves crackFocusShift of the way to 1 for each signal
// the view shows:
//
//   - the bot is the living seat with the least life (ties included);
//   - one of the bot's creatures is attacking o this combat (its
//     defending_player), so o was just hit.
//
// The fit to the audit: 1/3 → 0.50 for one signal, 0.625 for both. The
// expected damage keeps its 1/len(opps) share: raising it too kept
// attackers home in three judged positions where the judges swung (the
// lowest seat at 4, 16 and 20 life), and so did counting sets of three,
// which takes every opponent swinging everything at one seat.

// crackFocusShift is the share of the way to 1 each signal moves one
// opponent's chance of swinging at the bot (#8135's fit: 0.32 → 0.49).
const crackFocusShift = 0.25

// crackGangMax is the most opponents counted as swinging at the bot in
// one cycle: all three swinging everything at one seat is the
// crack-back's pessimism twice over.
const crackGangMax = 2

// crackSwing is one opponent's own swing at the bot's blockers at home:
// the life and poison that get through, and whether a commander's hit
// ends the game.
type crackSwing struct {
	lost, poison int
	commander    bool
}

// crackRead is what crackBackRead finds: the pooled swing's expected
// damage at 1/len(opps), the opponents whose swing alone kills, and each
// opponent's own swing in st.opps order.
type crackRead struct {
	eq           float64
	killers      int
	life, budget int
	swings       []crackSwing
}

// crackFocusChance is opponent o's chance of swinging at the bot in the
// crack-back, given whether the bot is the lowest seat. A nil o has no
// signal of its own.
func (st *state) crackFocusChance(o *SeatEval, lowest bool) float64 {
	if st.teamOpponents() {
		// #8521 (teams_play.go): the opposing team's attack is always at
		// the bot's team (CR 805.10a).
		return 1
	}
	n := max(len(st.opps), 1)
	miss := 1 - 1/float64(n)
	if lowest {
		miss *= 1 - crackFocusShift
	}
	if o != nil && st.hittingSeat(o.ID) {
		miss *= 1 - crackFocusShift
	}
	return 1 - miss
}

// botIsLowest reports whether the bot has the least life of the living
// seats, ties included.
func (st *state) botIsLowest() bool {
	if st.myEval == nil || len(st.opps) == 0 {
		return false
	}
	for _, o := range st.opps {
		if o != nil && !o.Eliminated && o.Life < st.myEval.Life {
			return false
		}
	}
	return true
}

// hittingSeat reports whether one of the bot's creatures is attacking
// seat (a player, or a planeswalker or battle it defends) this combat.
func (st *state) hittingSeat(seat string) bool {
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.AttackingTarget == "" {
			continue
		}
		if c.DefendingPlayer == seat || (c.DefendingPlayer == "" && c.AttackingTarget == seat) {
			return true
		}
	}
	return false
}

// crackFocusCost is crackCost with the death term as the chance the
// opponents that swing at the bot kill it together (crackDeathChance),
// each opponent at its crackFocusChance. A lone blocker their board can
// answer (#6791) adds one more lethal opponent, at the chance of one with
// no signal of its own.
func (p *Policy) crackFocusCost(st *state, home []*protocol.CardView) float64 {
	return p.crackFocusCostSkip(st, home, nil)
}

// crackFocusCostSkip is crackFocusCost with the creatures in skip left
// out of the expected damage, not out of the death chance
// (crack_sure_killer.go, #9937).
func (p *Policy) crackFocusCostSkip(st *state, home []*protocol.CardView, skip map[string]bool) float64 {
	r := p.crackBackRead(st, home, nil)
	eq := r.eq
	if len(skip) > 0 {
		eq = p.crackBackRead(st, home, skip).eq
	}
	lowest := st.botIsLowest()
	chance := make([]float64, len(r.swings))
	for i := range r.swings {
		var o *SeatEval
		if i < len(st.opps) {
			o = st.opps[i]
		}
		chance[i] = st.crackFocusChance(o, lowest)
	}
	dead := crackDeathChance(r, chance)
	if extra := p.answeredKillers(st, home); extra > 0 {
		c := st.crackFocusChance(nil, lowest)
		for range extra {
			dead = 1 - (1-dead)*(1-c)
		}
	}
	return st.w.lifeLossCost(r.life, eq) + p.cfg.CrackBackDeath*dead
}

// crackDeathChance is the chance the opponents that swing at the bot kill
// it together: the sum, over every set of at most crackGangMax of them
// whose swings add up to its life or its poison budget or that holds a
// lethal commander, of the chance that exactly that set swings at it.
// Each opponent meets the bot's whole home (blocking taps nothing).
func crackDeathChance(r crackRead, chance []float64) float64 {
	n := len(r.swings)
	if n == 0 || n > 10 {
		return 0
	}
	var dead float64
	for mask := 1; mask < 1<<n; mask++ {
		if bits.OnesCount(uint(mask)) > crackGangMax {
			continue
		}
		lost, poison, cmdr := 0, 0, false
		pr := 1.0
		for i := range n {
			if mask&(1<<i) == 0 {
				pr *= 1 - chance[i]
				continue
			}
			pr *= chance[i]
			lost += r.swings[i].lost
			poison += r.swings[i].poison
			cmdr = cmdr || r.swings[i].commander
		}
		if (r.life > 0 && lost >= r.life) || poison >= r.budget || cmdr {
			dead += pr
		}
	}
	return dead
}
