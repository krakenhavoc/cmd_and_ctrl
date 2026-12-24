package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cash_draw_land.go is Config.CashSpareDrawLands (#6765): a land that
// sacrifices itself to draw a card (Silent Clearing's "{1}, {T}, Sacrifice
// this land: Draw a card") is cashed in once the bot has the mana it wants.
//
// Such a row paid for the land in full (selfSacrificeCost: 1.00 for an
// untapped land), so a card (Weights.Hand, 1.20) for it netted 0.20, under
// PassThreshold, whatever the bot's mana: lands7's 176 audit games offered
// the horizon lands' draw 262 times and never made it. spare_mana.go
// (#5085) settled the same trade for a mana rock and left lands out.
//
// A land is spare when the bot's other mana sources reach RampWantCap, one
// land in hand counted as the next drop, and those on the battlefield
// alone reach what its hand and commander want (spareRockHandWant, the two
// dearest cards); it holds no spell with {X}, and no card in hand lacks a
// colour. A spare land costs a surplus land's keep value (landWantedValue)
// plus what its colours are worth (landGiveUpColors).
//
// Like a one-shot source (one_shot.go) it is cashed in only in ADR 0126
// §5's leftover windows, and after every other move that clears its bar,
// so it spends no mana a spell or a held answer wants.
//
// The land drop reads the same fact. Of two land drops otherwise alike,
// the one that will be a card goes first: judged-de3d513d-1016-s1 held
// Silent Clearing and a Plains with six lands out and no spell, and
// played the Plains. The bonus is a tie-break under land_order.go's
// sequencing prices.

// landDropSpareDraw is what a land that would be spare once played, and
// sacrifices itself to draw, adds to its land drop: over the colour fit of
// a colour the bot already makes, under each sequencing price (0.25).
const landDropSpareDraw = 0.1

// sacrificesToDraw reports whether land c's only use besides its mana is a
// row that sacrifices it to draw: no triggered row, no static row but its
// tapped entry (Racers' Ring), no other activated row, not a creature and
// one mana a turn at most.
func sacrificesToDraw(c *protocol.CardView) bool {
	if c == nil || !isLand(c) || isCreature(c) || c.IsCommander || repeatableMana(c) > 1 {
		return false
	}
	found := false
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		switch r.Kind {
		case "triggered":
			return false
		case "static":
			// How it entered says nothing about what it does since.
			if !strings.HasPrefix(r.Label, "Enters tapped") {
				return false
			}
		case "activated":
			if r.Purpose == nil || r.Purpose.Draws < 1 || r.Purpose.Discards > 0 || !sacrificesItself(c, r.Label) {
				return false
			}
			found = true
		}
	}
	return found
}

// manaToSpare reports that the bot needs no more than `sources` mana
// sources and one land drop from its hand, land c left out (see the file
// comment).
func (p *Policy) manaToSpare(st *state, sources int, c *protocol.CardView) bool {
	if st.seat == nil || sources < p.spareRockHandWant(st) || st.handShortOfMana(sources) {
		return false
	}
	drop := 0
	for i := range st.seat.Hand.Cards {
		h := &st.seat.Hand.Cards[i]
		if costHasX(h.ManaCost) {
			return false
		}
		if isLand(h) && h.InstanceID != c.InstanceID {
			drop = 1
		}
	}
	return sources+drop >= p.cfg.RampWantCap
}

// cashesDrawLand reports whether giving up src to its own draw row costs
// only a surplus land here: the bot's own spare land in a leftover window.
func (p *Policy) cashesDrawLand(st *state, src *protocol.CardView) bool {
	return p.cfg.CashSpareDrawLands && st.leftover && src != nil && src.Controller == st.me &&
		sacrificesToDraw(src) && p.manaToSpare(st, st.manaSources()-repeatableMana(src), src)
}

// spareDrawLandCost is what cashesDrawLand's land costs.
func (p *Policy) spareDrawLandCost(st *state, src *protocol.CardView) float64 {
	return st.landWantedValue(p.cfg, st.manaSources()-repeatableMana(src)) + p.landGiveUpColors(st, src)
}

// landDropDrawBonus is landDropSpareDraw for a land in hand that would be
// spare once played.
func (p *Policy) landDropDrawBonus(st *state, c *protocol.CardView) float64 {
	if p.cfg.CashSpareDrawLands && sacrificesToDraw(c) && p.manaToSpare(st, st.manaSources(), c) {
		return landDropSpareDraw
	}
	return 0
}
