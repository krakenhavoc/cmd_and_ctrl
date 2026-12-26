package heuristic

import (
	"slices"
	"sync"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// computed_mana.go — #7249: a mana row whose output is computed.
//
// The Tron lands, Gaea's Cradle and Cabal Coffers publish no `produced`
// string, so repeatableMana and the turn planner guessed one mana of no
// colour for each: a search could not tell that Urza's Tower completes
// Tron, and manaSources counted an assembled Tron as three, not seven. The server now sends `produces_now`, what the row would add
// (on a search option, once the card entered). With
// Config.ReadComputedMana the policy reads it as the row's `produced`,
// so every reader of `produced` sees it without learning a new field.

// withComputedMana is v with each mana row that carries produces_now and
// no produced reading produces_now as its produced, on the battlefield
// and on the pending choices' options, the two places the server stamps
// it. The view is copied only where a row changes; a board with no
// computed row comes back as it is.
//
// The battlefield copy comes from m (perf9, #3615): the runner hands one
// view to every hook of a window (the decision, the concession check,
// the target and discard orders, the mana keep…), and each built its
// own copy of the whole board. A GameView is read-only once built
// (protocol.ViewOfGameSince), so one copy per view is the same board.
func withComputedMana(v protocol.GameView, m *computedManaMemo) protocol.GameView {
	if cards, ok := m.battlefield(v.Battlefield.Cards); ok {
		v.Battlefield.Cards = cards
	}
	var choices []protocol.PendingChoiceView
	for i := range v.PendingChoices {
		cards, ok := cardsWithComputedMana(v.PendingChoices[i].Options)
		if !ok {
			continue
		}
		if choices == nil {
			choices = slices.Clone(v.PendingChoices)
		}
		choices[i].Options = cards
	}
	if choices != nil {
		v.PendingChoices = choices
	}
	return v
}

// withComputedHandMana is v with produces_now read as produced on the
// cards in seat's own hand (judged84, Config.LandDropReadsComputedMana).
// The server stamps it there only on a land, as what the land's
// board-read row would add once played, so the land drop's mana reads
// (withUntappedLand) count an Urza's Mine that completes Tron as the
// {C}{C} it adds. The seats are copied only when a row changes.
func withComputedHandMana(v protocol.GameView, seat string) protocol.GameView {
	for i := range v.Seats {
		if v.Seats[i].ID != seat {
			continue
		}
		cards, ok := cardsWithComputedMana(v.Seats[i].Hand.Cards)
		if !ok {
			return v
		}
		v.Seats = slices.Clone(v.Seats)
		v.Seats[i].Hand.Cards = cards
		return v
	}
	return v
}

// cardsWithComputedMana is cards with produces_now read as produced, and
// whether any row changed. The input is never written.
func cardsWithComputedMana(cards []protocol.CardView) ([]protocol.CardView, bool) {
	var out []protocol.CardView
	for i := range cards {
		rows := cards[i].ManaAbilities
		var fixed []protocol.ManaAbilityView
		for j := range rows {
			if rows[j].ProducesNow == "" || rows[j].Produced != "" {
				continue
			}
			if fixed == nil {
				fixed = slices.Clone(rows)
			}
			fixed[j].Produced = fixed[j].ProducesNow
		}
		if fixed == nil {
			continue
		}
		if out == nil {
			out = slices.Clone(cards)
		}
		out[i].ManaAbilities = fixed
	}
	return out, out != nil
}

// searchComputedMana is what a searched land's computed mana row adds
// over the one mana a land is taken to make: Urza's Tower beside a Mine
// and a Power-Plant adds {C}{C}{C}, two more than a basic, each worth a
// mana source. Only a row the server computed (produces_now) is read,
// so a fixed {C}{C} (Ancient Tomb) prices as it did. Zero for a nonland
// and with Config.ReadComputedMana off.
func (p *Policy) searchComputedMana(st *state, c *protocol.CardView) float64 {
	if !p.cfg.ReadComputedMana || c == nil || !isLand(c) {
		return 0
	}
	best := 0
	for i := range c.ManaAbilities {
		ab := &c.ManaAbilities[i]
		if ab.ProducesNow == "" || !ab.TapCost || ab.SacrificeCost || ab.ExileSelf {
			continue
		}
		if n := manaAmount(ab.ProducesNow) - manaValue(ab.ManaCost, 0); n > best {
			best = n
		}
	}
	if best <= 1 {
		return 0
	}
	return float64(best-1) * st.w.ManaSource
}

// computedManaMemo keeps the last battlefield cardsWithComputedMana
// read and its answer. Its key is the slice's identity (first element
// and length): views are built fresh and never written (#3615), and the
// memo holds the slice, so its array cannot be reused while it is kept.
// The copy is capacity-clipped, so an append by one state cannot write
// into another's board. Safe for concurrent use (deficitPolicy is
// shared by every seat).
type computedManaMemo struct {
	mu  sync.Mutex
	in  []protocol.CardView
	out []protocol.CardView
	ok  bool
}

func (m *computedManaMemo) battlefield(cards []protocol.CardView) ([]protocol.CardView, bool) {
	if len(cards) == 0 {
		return cardsWithComputedMana(cards)
	}
	m.mu.Lock()
	if len(m.in) == len(cards) && &m.in[0] == &cards[0] {
		out, ok := m.out, m.ok
		m.mu.Unlock()
		return out, ok
	}
	m.mu.Unlock()
	out, ok := cardsWithComputedMana(cards)
	out = slices.Clip(out)
	m.mu.Lock()
	m.in, m.out, m.ok = cards, out, ok
	m.mu.Unlock()
	return out, ok
}
