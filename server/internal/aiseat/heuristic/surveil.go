package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// surveil.go prices a surveil (#3615, CR 701.25a): look at the top N
// cards, put any number into the graveyard and the rest back on top.
//
// Before, the surveil prompt had no rule and fell to "unrecognised
// choice", so every card stayed on top: the twelfth land in a row as
// much as the card the hand needs. It is a scry whose bottom is the
// graveyard, so it is priced as the scry is: a card whose drawValue is
// below ScryKeep goes (scry_value.go).

// surveilValue prices one surveil answer by the cards it puts into the
// graveyard; surplus prices a land among them as a late one, the answer
// keeping the lands the hand needs on top (#9814, look_lands_fill.go).
func (st *state) surveilValue(cfg Config, graveyard []string, lookup func(string) *protocol.CardView, surplus bool) float64 {
	var v float64
	for _, id := range graveyard {
		v += st.lookAwayValue(cfg, lookup(id), surplus)
	}
	return v
}
