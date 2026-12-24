package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exile_next_put.go is Config.ExileKeepsNextPut (#7625): how many cards
// Winter, Cynical Opportunist exiles, read by what the rest of the
// graveyard still does.
//
// The trigger comes back every one of the bot's end steps while four card
// types are left in its graveyard. valueExileForPut (exile_put.go) charges
// a flat exiledYardCost for each card, so the best permanent was worth the
// whole graveyard around it: the bot exiled 13 of 14 cards for Yedora
// where four cards put Professor Onyx (judged-75806b65-877-s1), and all
// nine for Grim Flayer where three put Demonic Covenant
// (judged-8f3ddf9f-1395-s2). In both, the small set leaves four types, so
// the permanent it passes over is put a turn later, and the big one leaves
// nothing.
//
// With the switch on a set also earns what the next end step puts out of
// the cards it leaves: valueExileForPut's own price of them, discounted by
// handTurnDiscount for the turn's wait. The price of the permanent put is
// not changed here. Choosing nothing earns no such credit, so the switch
// moves the choice between sets and never makes the bot decline the put.

// graveyardTypes are the card types counted among cards in a graveyard,
// lowercase, as a type line prints them.
var graveyardTypes = append([]string{"instant", "kindred", "sorcery", "tribal"}, permanentTypes...)

// nextPutTypes is how many card types the exiled set needs among it.
const nextPutTypes = 4

// distinctGraveyardTypes counts the card types among cards, by each card's
// front face.
func distinctGraveyardTypes(cards []*protocol.CardView) int {
	seen := map[string]bool{}
	for _, c := range cards {
		tl, _, _ := strings.Cut(strings.ToLower(c.TypeLine), "//")
		tl, _, _ = strings.Cut(tl, "—")
		for _, w := range strings.Fields(tl) {
			if w == "tribal" {
				w = "kindred" // the type's former name
			}
			if slices.Contains(graveyardTypes, w) {
				seen[w] = true
			}
		}
	}
	return len(seen)
}

// keptForNextPut is what the cards an answer to the exile pick leaves in
// the graveyard are worth to the same trigger at the bot's next end step.
// Zero with the switch off, for the empty answer, when the trigger's
// source is no longer the bot's on the battlefield, or when too few types
// are left.
func (p *Policy) keptForNextPut(st *state, ch *protocol.PendingChoiceView, named []string) float64 {
	if !p.cfg.ExileKeepsNextPut || len(named) == 0 {
		return 0
	}
	if src := st.bf[ch.Source]; src == nil || src.Controller != st.me {
		return 0
	}
	var left []*protocol.CardView
	var ids []string
	for i := range ch.Options {
		if o := &ch.Options[i]; !slices.Contains(named, o.InstanceID) {
			left = append(left, o)
			ids = append(ids, o.InstanceID)
		}
	}
	if distinctGraveyardTypes(left) < nextPutTypes {
		return 0
	}
	v, ok := p.valueExileForPut(st, ch, ids)
	if !ok {
		return 0
	}
	// The next set need not take every card left, so their count is not
	// charged.
	return handTurnDiscount * max(v+exiledYardCost*float64(len(ids)), 0)
}
