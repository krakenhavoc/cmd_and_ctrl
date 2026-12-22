package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// impulse_pick.go is Config.ImpulsePickPlayable (#7294, #3615 judged29).
//
// Florian, Voldaren Scion asks "exile one of those cards (you may play it
// this turn)" over cards still in the bot's library, so the pick fell to
// valueTakenFromLibrary, the tutor price: the dearest card in the look
// won whether or not the bot could play it before the turn ends, and the
// card was lost. judged29 saw Demon of Fate's Design (6) exiled with two
// mana up and Sol Ring in the look (judged-5ae88e3b-1762-s2), and The
// Lord of Pain (5) exiled with every source tapped and a land drop left
// (judged-d088ae78-1632-s0).
//
// With the switch, a library pick whose named card may be played this
// turn only is priced by whether the bot can play it now:
//
//   - a land, when it is the bot's own main phase and it has a land drop
//     left;
//   - any other card, when its mana value (X as 0) fits the untapped
//     mana and the pool, and it is an instant, has flash, or it is the
//     bot's own main phase.
//
// A playable card keeps the tutor price. An unplayable one is worth a
// twentieth of it, a tiebreak only: it is exiled and never played. Colours
// and cost reductions are not read, so a card that fits the mana count is
// counted playable.
//
// Prompts that let the card be played until the end of the next turn
// (Tectonic Giant, Strongbox Raider) keep the tutor price, and so does
// Expressive Iteration, whose named card goes to the bottom.

// impulseThisTurnMarkers are the prompt wordings that grant the play for
// this turn only.
var impulseThisTurnMarkers = []string{"(you may play it this turn)", "this turn you may play it"}

// impulseUnplayableShare is what an unplayable card keeps of its price.
const impulseUnplayableShare = 0.05

// isImpulseThisTurn reports whether the prompt's named card is exiled with
// a play permission for this turn only.
func isImpulseThisTurn(ch *protocol.PendingChoiceView) bool {
	if ch == nil {
		return false
	}
	r := strings.ToLower(ch.Reason)
	if strings.Contains(r, "the other is exiled") {
		return false
	}
	for _, m := range impulseThisTurnMarkers {
		if strings.Contains(r, m) {
			return true
		}
	}
	return false
}

// playableThisTurn reports whether the bot can play c before the turn
// ends, from what it has untapped now.
func (st *state) playableThisTurn(c *protocol.CardView) bool {
	if c == nil || st.seat == nil {
		return false
	}
	ownMain := st.myTurn && (st.step == "precombat_main" || st.step == "postcombat_main")
	if isLand(c) {
		return ownMain && st.seat.LandDropsPerTurn > st.seat.LandsPlayedThisTurn
	}
	if !ownMain && !isType(c, "instant") && !hasKeyword(c, "flash") {
		return false
	}
	budget := st.myMana + protocol.ManaPoolTotal(st.seat.ManaPool)
	return manaValue(c.ManaCost, 0) <= budget
}

// valueImpulsePick prices a this-turn-only impulse pick over the bot's own
// library by what it can play. ok is false with the switch off, or for any
// other prompt.
func (st *state) valueImpulsePick(cfg Config, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !cfg.ImpulsePickPlayable || !isImpulseThisTurn(ch) {
		return 0, false
	}
	base, ok := st.valueTakenFromLibrary(cfg, ch, nil)
	if !ok {
		return 0, false
	}
	opts := make(map[string]*protocol.CardView, len(ch.Options))
	for i := range ch.Options {
		opts[ch.Options[i].InstanceID] = &ch.Options[i]
	}
	v := base
	for _, id := range named {
		c := opts[id]
		if c == nil {
			continue
		}
		take := libraryTakeFloor + st.searchValue(cfg, c)
		if !st.playableThisTurn(c) {
			take *= impulseUnplayableShare
		}
		v += take
	}
	return v, true
}
