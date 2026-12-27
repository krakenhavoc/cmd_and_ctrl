package heuristic

import (
	"encoding/json"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_unlocked.go is Config.LandfallBestCastPricesUnlocked (#9041,
// bot244): LandfallPayoffBestCast (#7379) cast the best-priced
// landfall payoff before the land drop only when the land made no hand
// card payable. A land that did unlock one kept the land first, even
// when the bot then priced the payoff above the card the land unlocked
// and cast the payoff anyway.
//
// In bot244's seed 24400002 (simic-ramp, jund-landfall, otc-desert-bloom
// and m3c-tricky-terrain, game 4c636458) turn 2, Lord Windgrace's seat
// held Druid Class and Earthbender Ascension with City of Brass and
// Delighted Halfling up and a Forest in hand. The Forest made Earthbender's {2}{G} payable, so the land went
// first; the bot then cast Druid Class (+4.45) over Earthbender (+2.23),
// and the Forest gained it no life. Druid Class first, then the Forest,
// casts the same card with its landfall trigger.
//
// outpricesUnlocked prices each card the land unlocks as a cast of it from
// hand that names no target, as rocknow.go's nextTurnBest prices a card
// not on offer this turn, and reports whether v is above every one of
// them. When it is, the bot casts the payoff this turn whichever goes
// first, so the payoff goes first.
func (p *Policy) outpricesUnlocked(st *state, land *protocol.CardView, v float64) bool {
	for _, c := range p.landUnlockedCards(st, land, false) {
		raw, err := json.Marshal(castParams{InstanceID: c.InstanceID, FromZone: "hand"})
		if err != nil {
			return false
		}
		m := legal.Move{Kind: legal.KindCast, Type: legal.TypeCastSpell, Params: raw, Label: "Cast " + c.Name}
		if u, _ := p.valueOf(st, m); u >= v {
			return false
		}
	}
	return true
}
