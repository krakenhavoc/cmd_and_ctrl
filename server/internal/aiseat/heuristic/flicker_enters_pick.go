package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// flicker_enters_pick.go is Config.FlickerSparesEntersPicks (#8028, bot80):
// a declared flicker of an opponent's nontoken permanent with a "when
// this enters" row earns no flicker price, at once (TargetPurpose.Flickers)
// or later (FlickersLater).
//
// The permanent comes back as a new object (CR 400.7) and its enters
// trigger fires again for its controller. #7877 prices a delayed flicker's
// pick at phaseOutShare of its removal price, so on seed 9 turn 11 Roon
// of the Hidden Realm's exile of an opponent's Avenger of Zendikar, back
// at the end step to make a Plant for each of its owner's lands, would
// still be worth about a quarter of +237.67. With the switch such a pick
// keeps only what taking it out of combat is worth (CombatGrant while it
// attacks or blocks), and a token, which never comes back (CR 111.7),
// keeps its removal price.

// flickerRefires reports whether pick c is an opponent's nontoken
// permanent whose enters trigger a flicker would hand back to its
// controller (Config.FlickerSparesEntersPicks).
func (p *Policy) flickerRefires(st *state, c *protocol.CardView) bool {
	if !p.cfg.FlickerSparesEntersPicks || c == nil || c.IsToken || c.Controller == st.me {
		return false
	}
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "triggered" && r.Enters {
			return true
		}
	}
	return false
}

// refiredFlickerValue is what such a pick is worth: CombatGrant while it
// is in combat, which the flicker takes it out of, and nothing otherwise.
func (p *Policy) refiredFlickerValue(st *state, c *protocol.CardView) float64 {
	if inCombatNow(st, c) {
		return p.cfg.CombatGrant
	}
	return 0
}
