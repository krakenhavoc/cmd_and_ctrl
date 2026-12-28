package heuristic

import (
	"encoding/json"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// scry_rank.go is Config.ScryKeepsByRank (#9141, look11's audit of the
// bot's scry, surveil and library-top choices).
//
// legal offered a scry or a surveil keep all in the order seen, all away,
// and exactly one away with the rest in the order seen. The bot priced
// each card it sent away (ScryKeep against drawValue) and never the order
// of the cards it kept, so:
//
//   - a scry 2 showing an uncastable top end over the land the hand needs
//     kept both in the order seen, and the next draw was the card the bot
//     couldn't cast while the land waited a turn; and
//   - a scry 3 or more showing two cards below ScryKeep could send only
//     one of them to the bottom.
//
// With the switch on, SearchOrder (search_order.go) ranks the shown cards
// by the price of keeping each, the negative of the price of sending that
// card alone away, and legal offers "keep the k best, best first, the
// rest away" for each k (legal/scry_order.go). Each answer is then also
// priced by the card it leaves on top, the bot's next draw, at a tenth of
// what its draw value falls short of the best kept card's, as look_at_top.go
// and an ordered put_in_library price theirs at a tenth. Measured from the
// best kept card, so the term never turns a keep into a bottom: it only
// orders the kept cards. A top card the
// bot can't cast next turn over the land it needs, with no land in hand,
// is priced as a dead draw (topStrandsLand, top_order.go), and legal also
// offers keep all with each card pulled to the front, so the land can be
// drawn first.

// scryKeepScores is the price of keeping each card of the bot's own
// scry or surveil ch: what sending that card alone away costs.
func (p *Policy) scryKeepScores(st *state, ch *protocol.PendingChoiceView) map[string]float64 {
	out := make(map[string]float64, len(ch.Options))
	for i := range ch.Options {
		id := ch.Options[i].InstanceID
		cp := choiceParams{ChoiceID: ch.ID, TopOrder: []string{}}
		if ch.Kind == choiceSurveil {
			cp.Graveyard = []string{id}
		} else {
			cp.Bottom = []string{id}
		}
		raw, err := json.Marshal(cp)
		if err != nil {
			continue
		}
		v, _ := p.choiceValue(st, legal.Move{Type: legal.TypeResolveChoice, Params: raw})
		out[id] = -v
	}
	// #9814 (look_lands_fill.go): the lands the hand needs over the rest.
	p.lookRankLands(st, ch, out)
	return out
}

// scryTopValue prices a scry's or a surveil's kept order by its first
// card, the bot's next draw: a tenth of what that card's draw value falls
// short of the best kept card's, so the best card on top costs nothing and
// the choice of which cards to keep is never changed by it. A top card the
// bot can't cast next turn over the land it needs, with no land in hand,
// is priced as a draw worth nothing (topStrandsLand, top_order.go). Zero
// with the switch off, nothing kept, or a card the bot does not own or
// cannot see.
func (p *Policy) scryTopValue(st *state, top []string, lookup func(string) *protocol.CardView) float64 {
	if !p.cfg.ScryKeepsByRank || len(top) < 2 {
		return 0
	}
	best := 0.0
	for _, id := range top {
		c := lookup(id)
		if c == nil || c.Name == "" || (c.Owner != "" && c.Owner != st.me) {
			return 0
		}
		best = max(best, st.drawValue(p.cfg, c))
	}
	first := st.drawValue(p.cfg, lookup(top[0]))
	if p.topStrandsLand(st, top, lookup) {
		// The draw is dead for a turn and the land drop is missed.
		first = 0
	}
	return 0.1 * (first - best)
}
