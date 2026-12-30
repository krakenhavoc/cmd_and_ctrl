package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// food_life.go is #7080's Config.FoodFeedsLifePayoffs: a Food is a
// life-gain event for the cards that pay one off.
//
// Gourmand's Talent's level 2 makes a 3/3 Raccoon on the first life gain
// of each turn, and its price counts the life gain the bot expects
// (expectedLifeGain): lifelink and declared triggers, but not the Foods
// on its board, so a Food deck's level 2 kept the flat 0.50. The Food row
// now declares its 3 life (owner decision, 2026-12-23), and with the
// switch on:
//
//   - each Food the bot controls is one expected life-gain event, at most
//     one a turn over engineTurns: each also costs {2};
//   - eating a Food adds, to the flat ActivateBase, what one life-gain
//     event pays the bot now: its declared life-gain payoffs and its rows
//     that fire on life gain;
//   - when the only such payoff fires once a turn and has fired this turn,
//     or is a level the bot's Class has yet to gain, the Food waits for
//     it: below passing, unless the bot is in the danger zone or the Food
//     is dying anyway.
//
// A Food with nothing to feed keeps ActivateBase, so nothing else about
// eating Foods changes.

// foodRow is c's activated row that sacrifices c itself for mana and
// gains its controller life, the shape of a Food's; nil when c has none.
// A creature or a land gives up more than a Food does, and so does a
// nontoken artifact another permanent made a Food (#7079).
func foodRow(c *protocol.CardView) *protocol.ActivatedAbilityView {
	if c == nil || c.Unimplemented {
		return nil
	}
	for i := range c.ActivatedAbilities {
		if r := &c.ActivatedAbilities[i]; isFoodRow(c, r) {
			return r
		}
	}
	return nil
}

func isFoodRow(c *protocol.CardView, r *protocol.ActivatedAbilityView) bool {
	// A Lander token's type line contains "land", so the land type is read
	// as a word.
	return r != nil && !isCreature(c) && !slices.Contains(strings.Fields(c.TypeLine), "Land") && r.SacrificeSelf && r.ManaCost != "" && r.Purpose != nil && r.Purpose.LifeGain > 0 &&
		(r.GrantedBy == nil || c.IsToken)
}

// foodLifeGain is the life-gain events the bot's Foods make over the
// window, one a turn, and the life they gain.
func (st *state) foodLifeGain(cfg Config) (events, life float64) {
	if !cfg.FoodFeedsLifePayoffs {
		return 0, 0
	}
	var gains []int
	for _, b := range st.bfCards() {
		if b.Controller != st.me {
			continue
		}
		if r := foodRow(b); r != nil {
			gains = append(gains, r.Purpose.LifeGain)
		}
	}
	slices.Sort(gains)
	slices.Reverse(gains)
	for _, g := range gains[:min(len(gains), engineTurns)] {
		events++
		life += float64(g)
	}
	return events, life
}

// foodPayoff is what eating src through row adds to its price: what the
// life gain pays the bot's permanents. waits is true when that is nothing
// only because each once-a-turn payoff has fired this turn already, or
// its Class has not reached the level that has one.
func (p *Policy) foodPayoff(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) (v float64, waits bool) {
	if !p.cfg.FoodFeedsLifePayoffs || src == nil || src.Controller != st.me || src.Unimplemented || !isFoodRow(src, row) {
		return 0, false
	}
	v = st.lifeGainPayoff(p.cfg)
	gained := st.gainedLifeThisTurn()
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if b.Controller != st.me || b.Unimplemented {
			continue
		}
		for j := range b.ActivatedAbilities {
			for k := range b.ActivatedAbilities[j].LevelAdds {
				waits = waits || b.ActivatedAbilities[j].LevelAdds[k].Fires == "life_gain"
			}
		}
		for j := range b.AbilityRows {
			pp := b.AbilityRows[j].Purpose
			if b.AbilityRows[j].Kind != "triggered" || pp == nil || pp.Fires != "life_gain" {
				continue
			}
			if pp.OncePerTurn && gained {
				waits = true
				continue
			}
			v += st.firingValue(p.cfg, pp) + st.declaredTokenBodies(p.cfg, pp) + st.teamCountersFiring(pp)
			if pp.LoseLifeThatMuch && len(st.opps) > 0 {
				v += p.cfg.DamageToOpponent * float64(row.Purpose.LifeGain)
			}
		}
	}
	if v > 0 || st.myLife() <= st.w.DangerLife || p.dyingAnyway(st, src) > 0 {
		waits = false
	}
	return max(v, 0), waits
}

// gainedLifeThisTurn reports whether the log shows the bot gaining life
// this turn. The log is the view's recent tail, so a gain that has left
// it reads as none.
func (st *state) gainedLifeThisTurn() bool {
	if st.view == nil || st.seat == nil {
		return false
	}
	turn := st.view.Turn.Seq
	for i := len(st.view.Log) - 1; i >= 0; i-- {
		e := &st.view.Log[i]
		if e.Turn != 0 && e.Turn < turn {
			return false
		}
		if e.Turn == turn && e.Kind == protocol.LogLife && e.Seat == st.seat.Seat && e.Amount > 0 {
			return true
		}
	}
	return false
}
