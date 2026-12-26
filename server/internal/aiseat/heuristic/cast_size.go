package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_size.go is Config.PriceCountedBodies (#7653): a creature card whose
// size is a count is priced at that count when it is cast.
//
// Off the battlefield the view carries no power or toughness for a
// creature whose size the board or the graveyards decide, so a cast of one
// was priced as a 0/0. In judged-0c1c7067-1034-s1 four card types lay in
// the graveyards, so Pyrogoyf was a 4/5, and the bot cast the 2/4 Sawhorn
// Nemesis over it.
//
// A creature whose toughness is printed and only its power is a count
// (Necrogoyf's */4) keeps that toughness (Config.PriceCountedPower,
// #8451): the view's nonzero toughness says so, as "1+*" reads 0.
//
// Two counts are read: Purpose.SizeCounts (Lumra's lands, which #6699
// reads for a card that is returned), and the Tarmogoyf family's "number
// of card types among cards in all graveyards", off its static row's
// label, since every graveyard is open.
//
// What Pyrogoyf deals as it enters is left out: its row's label, "That
// creature deals damage equal to its power to any target", is also Flayer
// of the Hatebound's, which does nothing on a cast, and neither row
// declares when it fires.

// graveyardTypesLabel is the count the Tarmogoyf family's rows share.
const graveyardTypesLabel = "number of card types among cards in all graveyards"

// graveyardCardTypes are the card types such a count can find.
var graveyardCardTypes = [...]string{"artifact", "battle", "creature", "enchantment", "instant", "kindred", "land",
	"planeswalker", "sorcery"}

// countedBody is creature card c with the size it would have on the
// battlefield now, or c itself when the view gives its size or declares
// no count. The view is not touched.
func (p *Policy) countedBody(st *state, c *protocol.CardView) *protocol.CardView {
	if !p.cfg.PriceCountedBodies || c == nil || !isCreature(c) || c.Power != 0 {
		return c
	}
	if c.Toughness != 0 {
		// #8451: a printed toughness, so only the power is a count.
		if p.cfg.PriceCountedPower && c.Purpose != nil && c.Purpose.SizeCounts != "" {
			body := *c
			body.Power = st.sizeCount(c, c.Purpose.SizeCounts)
			return &body
		}
		return c
	}
	if c.Purpose != nil && c.Purpose.SizeCounts != "" {
		n := st.sizeCount(c, c.Purpose.SizeCounts)
		body := *c
		body.Power, body.Toughness = n, n
		return &body
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "static" {
			continue
		}
		label := strings.ToLower(r.Label)
		if !strings.HasPrefix(label, "power is") || !strings.Contains(label, graveyardTypesLabel) {
			continue
		}
		body := *c
		body.Power = st.graveyardTypes()
		body.Toughness = body.Power
		if strings.Contains(label, "plus 1") {
			body.Toughness++
		}
		return &body
	}
	return c
}

// graveyardTypes is the number of card types among cards in all
// graveyards.
func (st *state) graveyardTypes() int {
	n := 0
	for _, t := range graveyardCardTypes {
		for _, g := range st.graveyard {
			if typeLineWord(g.TypeLine, t) {
				n++
				break
			}
		}
	}
	return n
}
