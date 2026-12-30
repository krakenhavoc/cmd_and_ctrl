package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_opposing_tokens.go is Config.PriceSweepOpposingDeathTokens
// (#8305): a sweep's price gives each seat the creature tokens its rows
// make when its opponents' creatures die.
//
// sweepAftermath (#7090) gave back a dead creature's own self_dies tokens
// and charged its controller's edicts, and read no row that makes tokens
// when another player's creature dies. In data96's seed 9696403, round
// 12, the bot was on 9 life and cast Toxic Deluge for 6 (+20.02) into
// heuristic2's Overseer of the Damned ("whenever a nontoken creature an
// opponent controls dies, create a tapped 2/2 black Zombie"). The four
// nontoken creatures of heuristic2's opponents that died made it four
// Zombies, and three of them killed the bot on 3 the next round.
// Infernal Grasp on Mirko (+12.00) kept 9 life and gave nothing away.
//
// With the switch, each triggered row that `fires` on
// opponent_creature_dies or opponent_nontoken_creature_dies and declares
// its creature tokens' size fires once for each creature the sweep kills
// that an opponent of its controller controls (a token only for the
// first), times one plus its controller's death_extra_triggers (Teysa
// Karlov). A source the sweep also kills still counts: a leaves-the-
// battlefield trigger looks back (CR 603.10a). The tokens go on that
// seat's board, so the sweep's price falls by what they are worth to it.
//
// And a sweep is refused (sweepTokensKill) when it leaves the bot no
// creature and one live opponent's new tokens, with that seat's creatures
// the sweep leaves, have the power to deal the bot the life it has left
// after the cast (less an X paid in life): that seat's next attack kills
// it, as heuristic2's Zombies did.

// sweepOpposingDeathTokens is, by seat, the value of the creature tokens
// its opponent_creature_dies rows make from the deaths in dead, as a
// negative loss for sweepValueFor's loss map.
func (st *state) sweepOpposingDeathTokens(dead map[string]bool) map[string]float64 {
	if len(dead) == 0 {
		return nil
	}
	var out map[string]float64
	for _, src := range st.bfCards() {
		if src.Unimplemented {
			continue
		}
		for i := range src.AbilityRows {
			r := &src.AbilityRows[i]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil {
				continue
			}
			nontoken := pp.Fires == "opponent_nontoken_creature_dies"
			if !nontoken && pp.Fires != "opponent_creature_dies" {
				continue
			}
			each := st.countedTokensValue(src, pp)
			if each <= 0 {
				continue
			}
			n := 0
			for _, c := range st.bfCards() {
				if dead[c.InstanceID] && c.Controller != src.Controller && !(nontoken && c.IsToken) {
					n++
				}
			}
			if n == 0 {
				continue
			}
			if out == nil {
				out = map[string]float64{}
			}
			out[src.Controller] -= each * float64(n*(1+st.seatDeathExtraTriggers(src.Controller)))
		}
	}
	return out
}

// sweepTokensKill reports whether sweeps at X, cast by card, leave the bot
// no creature and give one live opponent tokens that, with its creatures
// the sweep leaves, deal the bot its last life. False with the switch off.
func (p *Policy) sweepTokensKill(st *state, card *protocol.CardView, sweeps []protocol.SweepView, x int, spares map[string]bool) bool {
	if !p.cfg.PriceSweepOpposingDeathTokens || len(sweeps) == 0 || st.view == nil {
		return false
	}
	life := st.myLife()
	if x > 0 && card != nil && paysXLife(card) {
		life -= x
	}
	if life <= 0 {
		return false
	}
	dead := st.sweepDeaths(sweeps, x, spares)
	if len(dead) == 0 {
		return false
	}
	power := map[string]int{}
	for _, c := range st.bfCards() {
		if !isCreature(c) || dead[c.InstanceID] {
			continue
		}
		if c.Controller == st.me {
			return false
		}
		if c.Power > 0 {
			power[c.Controller] += c.Power
		}
	}
	tokens := map[string]int{}
	for _, src := range st.bfCards() {
		if src.Unimplemented || src.Controller == st.me {
			continue
		}
		for i := range src.AbilityRows {
			r := &src.AbilityRows[i]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil || pp.CreatureTokenPower <= 0 {
				continue
			}
			nontoken := pp.Fires == "opponent_nontoken_creature_dies"
			if !nontoken && pp.Fires != "opponent_creature_dies" {
				continue
			}
			n := 0
			for _, c := range st.bfCards() {
				if dead[c.InstanceID] && c.Controller != src.Controller && !(nontoken && c.IsToken) {
					n++
				}
			}
			tokens[src.Controller] += n * countedTokens(src, pp) * pp.CreatureTokenPower * (1 + st.seatDeathExtraTriggers(src.Controller))
		}
	}
	for seat, t := range tokens {
		if ev := st.evals[seat]; t > 0 && ev != nil && !ev.Eliminated && t+power[seat] >= life {
			return true
		}
	}
	return false
}

// sweepOpposingTokensLoss is sweepOpposingDeathTokens for sweeps at X,
// sparing spares.
func (st *state) sweepOpposingTokensLoss(sweeps []protocol.SweepView, x int, spares map[string]bool) map[string]float64 {
	return st.expectedDeathValue(sweeps, x, spares, st.sweepOpposingDeathTokens)
}
