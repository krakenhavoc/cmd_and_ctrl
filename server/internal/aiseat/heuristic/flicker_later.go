package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// flicker_later.go is #7877's Config.PriceDelayedFlickers: a pick a clause
// exiles and returns at a later step (TargetPurpose.FlickersLater, The
// Eternal Wanderer's +1, back "at the beginning of that player's next end
// step") is priced by the turns it is gone, not as removal for good.
//
// The +1 declared nothing, so cardTargetValue priced an opposing pick as
// removed: on seed 9112 turn 9 the +1 on an opposing Elesh Norn, Grand
// Cenobite was +45.69, above the Wanderer's own −4 at +41.07 against
// thirteen opposing creatures, and Elesh Norn came back at her owner's end
// step.
//
// Config.OwnDelayedFlickersPriced (#8029, bot238) prices the bot's own pick
// as ownFlickerValue (flicker_picks.go) prices a flicker at once: it comes
// back at the end step as a new object (CR 400.7) and its enters trigger
// fires again, and a token never comes back (CR 111.7). Venser, the
// Sojourner's +2 at +1.70 tied Peregrine Drake, Thraben Inspector, a
// Forest and the bot's own Clue token (bot80, seed 9 turn 5).
//
// With the switch an opposing token keeps the removal price, since it
// never comes back (CR 111.7). Any other opposing pick is worth
// phaseOutShare of that price, the part of a table round it is gone for
// (it misses its owner's whole turn but the end step), plus CombatGrant
// while it is in combat, which it leaves. The bot's own pick keeps its
// ordinary price.

// delayedFlickerValue prices one permanent pick whose entry declares a
// delayed flicker. False when it declares none, the switch is off, the
// pick is the bot's own and OwnDelayedFlickersPriced is off, or it is not
// on the battlefield.
func (p *Policy) delayedFlickerValue(st *state, t targetRef, e *protocol.TargetPurposeView) (float64, bool) {
	if !p.cfg.PriceDelayedFlickers || e == nil || !e.FlickersLater || t.Kind == "player" {
		return 0, false
	}
	c := st.bf[t.ID]
	if c == nil {
		return 0, false
	}
	if c.Controller == st.me {
		if !p.cfg.OwnDelayedFlickersPriced {
			return 0, false
		}
		return p.ownFlickerValue(st, c)
	}
	removal := st.cardTargetValue(p.cfg, c.InstanceID)
	// #9690 (pending_answers.go): a teammate's Aura spell loses its host.
	undone := st.mateAuraWorth(p.cfg, c)
	if c.IsToken {
		return removal - undone, true
	}
	// #8028 (flicker_enters_pick.go): it comes back to enter again.
	if p.flickerRefires(st, c) {
		return p.refiredFlickerValue(st, c) - undone, true
	}
	v := phaseOutShare*removal - undone
	if inCombatNow(st, c) {
		v += p.cfg.CombatGrant
	}
	return v, true
}
