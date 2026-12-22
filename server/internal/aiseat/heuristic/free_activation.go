package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// free_activation.go is Config.PriceFreeActivations (#7120): an activation
// whose cost comes back to the bot is priced by what it does.
//
//   - Mikaeus, the Lunarch's "{T}, Remove a +1/+1 counter from Mikaeus: Put
//     a +1/+1 counter on each other creature you control" had the flat
//     ActivateBase, less a blocker. After combat on the turn before the
//     bot's own, the tap is free: Mikaeus untaps before it could block
//     (judged-0066d9fe-1424-s3). It is priced only there. On any earlier
//     window the bot loses nothing by waiting, and #5083's arena
//     (source_counter.go) lost games by tapping early for a counter.
//   - Carrion Feeder's sacrifice of a tapped Elvish Mystic with Meren of
//     Clan Nel Toth out and no creature card in the graveyard: Meren's end
//     step returns the Mystic to the battlefield, so the counters are free
//     (judged-e650f24c-794-s3).
//
// A tapped creature with nothing coming back for it keeps its whole price:
// it untaps on the bot's next turn, so its body is still worth having.

// tapIsFree reports whether a creature of the bot's that taps now untaps
// before it could attack or block: the next turn is the bot's, and this
// one has no combat left.
func (st *state) tapIsFree() bool {
	if st.beforeMyUntap {
		return true
	}
	if st.myTurn || (st.step != "postcombat_main" && st.step != "end") {
		return false
	}
	n := nextTurnSeat(st.view)
	if n < 0 || st.view.Seats[n].ID != st.me {
		return false
	}
	for _, u := range st.view.Turn.Upcoming {
		if blockersStillToCome[u.Step] {
			return false
		}
	}
	return true
}

// freeTeamCountersValue prices a {T} row that puts a +1/+1 counter on each
// other creature the bot controls, in a window where the tap is free, less
// the +1/+1 counters it takes off its source.
func (p *Policy) freeTeamCountersValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) (float64, bool) {
	if !p.cfg.PriceFreeActivations || src == nil || row == nil || src.Controller != st.me || !row.TapCost || !st.tapIsFree() {
		return 0, false
	}
	label := strings.ToLower(row.Label)
	// counts reports whether the row's counter goes on b.
	var counts func(id string, b *protocol.CardView) bool
	switch {
	case strings.Contains(label, "put a +1/+1 counter on each other creature you control"):
		counts = func(id string, b *protocol.CardView) bool { return id != src.InstanceID && isCreature(b) }
	case p.cfg.FreeArtifactTeamCounters && strings.Contains(label, "put a +1/+1 counter on each artifact creature you control"):
		// #7150: Steel Overseer, itself included.
		counts = func(_ string, b *protocol.CardView) bool { return isCreature(b) && isType(b, "artifact") }
	default:
		return 0, false
	}
	n := 0
	for id, b := range st.bf {
		if b.Controller == st.me && counts(id, b) && !b.CantHaveCounters {
			n++
		}
	}
	n *= st.counterMultiplier()
	if row.CounterCostSelf && row.CounterCostKind == "+1/+1" {
		n -= row.CounterCostN
	}
	if n <= 0 {
		return idleCounterDoubling, true
	}
	return float64(n) * (st.w.Power + st.w.Toughness), true
}

// recurredSacrifice reports whether the bot's end step returns creature c
// to the battlefield if it is sacrificed now: Meren of Clan Nel Toth's
// trigger, with c's mana value within the experience counters the bot has
// once c has died, and no other creature card in the graveyard for the
// trigger to take. An untapped creature is left alone: it can still
// attack or tap for mana this turn.
func (st *state) recurredSacrifice(c *protocol.CardView) bool {
	if c == nil || c.Controller != st.me || c.Owner != st.me || !isCreature(c) || c.IsToken || c.IsCommander || !c.Tapped ||
		len(c.ExiledIfItDies) > 0 || !st.myTurn || !stepUpcoming(st.view, "end") {
		return false
	}
	recurs := false
	for _, b := range st.bf {
		if b.Controller != st.me || b.InstanceID == c.InstanceID || b.Unimplemented {
			continue
		}
		for _, r := range b.AbilityRows {
			l := strings.ToLower(r.Label)
			recurs = recurs || (r.Kind == "triggered" && strings.Contains(l, "creature card to the battlefield if its mana value is at most your experience counters"))
		}
	}
	if !recurs {
		return false
	}
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID != st.me {
			continue
		}
		for j := range s.Graveyard.Cards {
			if isCreature(&s.Graveyard.Cards[j]) {
				return false
			}
		}
		return manaValue(c.ManaCost, 0) <= s.Counters["experience"]+1
	}
	return false
}

// stepUpcoming reports whether the turn still has the named step to come.
func stepUpcoming(v *protocol.GameView, step string) bool {
	for _, u := range v.Turn.Upcoming {
		if u.Step == step {
			return true
		}
	}
	return false
}

// recurredSacrificeValue prices a row whose whole cost is the sacrifice of
// one creature the end step returns, and which puts a +1/+1 counter on its
// source: the counter, and the experience counter the death is worth.
func (p *Policy) recurredSacrificeValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, sacrificed []string) (float64, bool) {
	if !p.cfg.PriceFreeActivations || src == nil || row == nil || src.Controller != st.me || len(sacrificed) != 1 ||
		row.TapCost || row.ManaCost != "" || row.LifeCost > 0 || sacrificed[0] == src.InstanceID ||
		!strings.Contains(strings.ToLower(row.Label), "sacrifice a creature: put a +1/+1 counter on this creature") {
		return 0, false
	}
	if src.CantHaveCounters || !st.recurredSacrifice(st.bf[sacrificed[0]]) {
		return 0, false
	}
	return float64(st.counterMultiplier())*(st.w.Power+st.w.Toughness) + p.cfg.DeathPayoff, true
}
