package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// impulse_pick.go is Config.ImpulsePickPlayable (#7294): "exile one of
// those cards (you may play it this turn)". Florian, Voldaren Scion,
// Nahiri's Warcrafting, Case of the Burning Masks and the s82 gap b157
// family name the card that is exiled with a window that closes at the
// end of the turn. Over the bot's own library the pick fell to
// valueTakenFromLibrary's tutor price, which takes the dearest card
// whether or not the bot can play it, and the card is lost if it
// cannot: #3615's judged29 saw Florian exile Demon of Fate's Design with
// two lands up over Sol Ring, and The Lord of Pain with every source
// tapped over a land it could still play.
//
// With the switch on, a named card the bot can play this turn keeps the
// tutor price (searchValue), and one it cannot is worth only the take
// floor, so every playable card outbids every unplayable one. Playable
// means: a land, in the bot's own main phase with a land drop left; a
// spell, when the bot's untapped sources and pool pay its mana cost and,
// unless it is an instant or has flash, in the bot's own main phase.
// Off, the arena's `heuristic-impulsepickraw`, the pick keeps the tutor
// price (over the library) or the flat score (over exile).
//
// Expressive Iteration's prompt names the card that goes to the BOTTOM
// ("the other is exiled, and you may play it this turn"); it does not
// contain impulsePickMarker and is not matched. Prompts that let the
// card be played until the end of the NEXT turn (Tectonic Giant) are
// not matched either: next turn's mana is not this turn's.

// ImpulsePickMarker is the text every "the named card may be played
// this turn" prompt carries. Exported for the aiseat test that pins the
// engine's wording.
const ImpulsePickMarker = "(you may play it this turn)"

// isImpulsePick reports whether ch names a card to exile with a play
// window that ends this turn.
func isImpulsePick(ch *protocol.PendingChoiceView) bool {
	return ch != nil && ch.Kind == "choose_cards" && len(ch.Options) > 0 &&
		strings.Contains(ch.Reason, ImpulsePickMarker)
}

// valueImpulsePick scores one answer to an impulse pick. The second
// return is false when the rule has no opinion: the switch is off or
// the prompt is not one.
func (p *Policy) valueImpulsePick(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.ImpulsePickPlayable || !isImpulsePick(ch) || st.seat == nil {
		return 0, false
	}
	opts := make(map[string]*protocol.CardView, len(ch.Options))
	for i := range ch.Options {
		opts[ch.Options[i].InstanceID] = &ch.Options[i]
	}
	var v float64
	for _, id := range named {
		c := opts[id]
		if c == nil {
			continue
		}
		v += libraryTakeFloor
		if p.playableThisTurn(st, c) {
			v += st.searchValue(p.cfg, c)
		}
	}
	return v, true
}

// playableThisTurn reports whether the bot can play c, a card it does
// not hold, before this turn ends.
func (p *Policy) playableThisTurn(st *state, c *protocol.CardView) bool {
	ownMain := st.myTurn && (st.step == "precombat_main" || st.step == "postcombat_main")
	if isLand(c) {
		return ownMain && st.seat.LandDropsPerTurn > st.seat.LandsPlayedThisTurn
	}
	if !ownMain && !instantSpeed(c) {
		return false
	}
	if c.ManaCost == "" {
		// No mana cost: its cost cannot be paid (CR 118.6).
		return false
	}
	return canPay(st.manaAvailable(p.manaModel(st)), parseManaCost(c.ManaCost, 0))
}
