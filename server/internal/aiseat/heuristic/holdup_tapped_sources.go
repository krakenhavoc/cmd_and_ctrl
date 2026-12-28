package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// holdup_tapped_sources.go is #6770's Config.HoldUpChargesTappedSources
// (judged62, `judged-3017aefc-1425-s2`, seed 6262306, round 7).
//
// holdUp asks whether the turn's line leaves a held counterspell or
// shield castable by paying the line's mana costs from the bot's mana.
// An activation's cost can also tap permanents: station and "tap another
// untapped creature" (TapIDs), crew (CrewIDs), waterbend (WaterbendIDs),
// and the source's own {T}. When a tapped permanent is a mana source its
// mana is spent as surely as a mana cost's, but the line was paid from
// the whole pool. In judged62's window every land was tapped, Llanowar
// Loamspeaker and Commander's Sphere paid Counterspell's {U}{U}, and the
// bot stationed Exploration Broodship by tapping the Loamspeaker (+0.30):
// a cost with no mana in it, so holdUp read the hold as kept.
//
// With the switch on, holdUp pays the line from the mana left once the
// line's tapped sources are gone, and ActivationsKeepAnswer's stranded
// hold (activation_answer.go) does the same for a cost with no mana.

// lineTappedSources are the untapped mana sources the activations among
// moves[line] tap as a cost, or nil.
func (p *Policy) lineTappedSources(st *state, moves []legal.Move, line []int) map[string]bool {
	if !p.cfg.HoldUpChargesTappedSources {
		return nil
	}
	var out map[string]bool
	for _, i := range line {
		if i < 0 || i >= len(moves) || moves[i].Kind != legal.KindActivate {
			continue
		}
		for id := range p.activationTappedSources(st, decode[activateParams](moves[i].Params)) {
			if out == nil {
				out = map[string]bool{}
			}
			out[id] = true
		}
	}
	return out
}

// activationTappedSources are the untapped permanents with a mana ability
// that activation ap taps as part of its cost.
func (p *Policy) activationTappedSources(st *state, ap activateParams) map[string]bool {
	var out map[string]bool
	add := func(id string) {
		c := st.bf[id]
		if c == nil || c.Tapped || c.Controller != st.me || len(c.ManaAbilities) == 0 {
			return
		}
		if out == nil {
			out = map[string]bool{}
		}
		out[id] = true
	}
	for _, ids := range [][]string{ap.TapIDs, ap.CrewIDs, ap.WaterbendIDs} {
		for _, id := range ids {
			add(id)
		}
	}
	if row := rowAt(st.bf[ap.SourceCardID], ap.AbilityIndex); row != nil && row.TapCost {
		add(ap.SourceCardID)
	}
	return out
}

// manaWithout is the bot's mana with the permanents in skip left out.
func (p *Policy) manaWithout(st *state, skip map[string]bool) []manaUnit {
	mm := p.manaModel(st)
	mm.skip = skip
	return st.manaAvailable(mm)
}
