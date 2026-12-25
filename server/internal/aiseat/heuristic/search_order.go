package heuristic

import (
	"encoding/json"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// search_order.go is Config.SearchOrderByPick (#8154): a library search
// the enumerator caps offers the cards the bot prices highest.
//
// legal offers a search MaxExpansionPerSource picks (12). Lands are folded
// by name, so a basic-land search is never cut, but a search that can find
// any card is: bot108's Entombs, Vile Entombers, Buried Alives, Survivals
// and Razaketh tutors each saw 12 or 13 cards from libraries of 25 to 91,
// in library order. In 15 of those 18 searches, the card the bot prices
// highest over the whole list was not on it. Razaketh fetched Woodland
// Cemetery with Ghalta, Grave Titan and Archon of Cruelty in the library.
//
// Each candidate is priced as one take of it alone (choiceValue), the
// same price the bot then picks by, so the cut keeps what the pick would
// choose. For a search that takes several cards (Buried Alive's three)
// the single-card price ranks the pool and the sets are built from its
// top. The prices are worked out once, when the hook is built, under the
// policy's lock; the returned function only reads them.
//
// Off (the baseline, the pinned heuristic, and the arena's
// `heuristic-without:SearchOrderByPick`) the hook is nil, and the picks
// are the library's first twelve, as before.

// SearchOrder implements aiseat.SearchOrderer: each candidate of the bot's
// own open library search, by the price of taking it alone. Nil with the
// switch off or no such search open, which keeps the library's order.
func (p *Policy) SearchOrder(in aiseat.Input) legal.SearchOrder {
	if !p.cfg.SearchOrderByPick {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	st := p.newState(in)
	score := map[string]float64{}
	for i := range st.view.PendingChoices {
		ch := &st.view.PendingChoices[i]
		if ch.Kind != choiceSearchLibrary || ch.Chooser != st.me {
			continue
		}
		for j := range ch.Options {
			id := ch.Options[j].InstanceID
			raw, err := json.Marshal(choiceParams{ChoiceID: ch.ID, CardIDs: []string{id}})
			if err != nil {
				continue
			}
			score[id], _ = p.choiceValue(st, legal.Move{Type: legal.TypeResolveChoice, Params: raw})
		}
	}
	if len(score) == 0 {
		return nil
	}
	return func(c legal.TargetCandidate) float64 { return score[c.ID.String()] }
}

// Compile-time proof that the heuristic is a SearchOrderer.
var _ aiseat.SearchOrderer = (*Policy)(nil)
