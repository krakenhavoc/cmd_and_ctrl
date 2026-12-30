package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// dies_returns.go is #7615's Config.DeathsReadReturns: a dies trigger that
// returns a creature card from the graveyard (Undead Butler) pays only
// when there is one to return.
//
// judged-bac0c0dc-495-s3: the bot's own Plaguecrafter made it sacrifice,
// and it gave up Undead Butler with no creature card in its graveyard. A
// dies row that declares nothing is credited DeathPayoff whatever the
// board, so the Butler looked like the cheap one. The row now declares
// its return (`fires: self_dies` with a `graveyard_return`), and with the
// switch on:
//
//   - the row pays what the graveyard holds for it: a card at Weights.Hand,
//     or nothing;
//   - a creature card given up while such a creature stays behind an empty
//     graveyard is what that creature will return, so the pick is credited
//     one DeathPayoff.

// deathReturn is what triggered row r returns when its source dies, nil
// when it declares nothing.
func deathReturn(r *protocol.AbilityRowView) *protocol.GraveyardReturnView {
	if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "self_dies" {
		return nil
	}
	return r.Purpose.GraveyardReturn
}

// returnFuel is the credit for the bot's own permanents ids going to its
// graveyard while a creature it keeps has a dies return with nothing to
// take there yet.
func (st *state) returnFuel(cfg Config, ids []string) float64 {
	if !cfg.DeathsReadReturns || st.seat == nil {
		return 0
	}
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.Unimplemented || slices.Contains(ids, b.InstanceID) {
			continue
		}
		for i := range b.AbilityRows {
			gr := deathReturn(&b.AbilityRows[i])
			if gr == nil || st.graveyardReturnValue(gr) > 0 {
				continue
			}
			for _, id := range ids {
				c := st.bf[id]
				if c != nil && c.Owner == st.me && !c.IsToken && !c.IsCommander && len(c.ExiledIfItDies) == 0 && returnKindMatches(c, gr.Kind) {
					return cfg.DeathPayoff
				}
			}
		}
	}
	return 0
}
