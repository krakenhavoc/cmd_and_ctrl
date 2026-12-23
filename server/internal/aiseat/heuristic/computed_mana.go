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
func withComputedMana(v protocol.GameView) protocol.GameView {
	if cards, ok := cardsWithComputedMana(v.Battlefield.Cards); ok {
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

// computedManaMemo is withComputedMana for the hooks of one window
// (#7383). The runner hands the same view to every hook it asks in a
// window (the decision, ShouldConcede, TargetOrder, DiscardPrice,
// CostFuelPrice, ManaKeep, XOffer, Rank, ...), and each builds its own
// state; on a board with a computed row (Cradle, Coffers, Tron) each
// copied the whole battlefield again. A view is read-only once built, so
// the same battlefield and pending-choice slices give the same answer:
// the memo keeps the last view's inputs (which keeps their arrays alive,
// so their addresses cannot be reused) and hands back its copy.
type computedManaMemo struct {
	mu                  sync.Mutex
	ok                  bool
	inCards, outCards   []protocol.CardView
	inChoice, outChoice []protocol.PendingChoiceView
}

// apply is withComputedMana(v), copying the board only when v's
// battlefield or pending choices are not the ones the last call saw.
func (m *computedManaMemo) apply(v protocol.GameView) protocol.GameView {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ok && sameSlice(m.inCards, v.Battlefield.Cards) && sameSlice(m.inChoice, v.PendingChoices) {
		v.Battlefield.Cards, v.PendingChoices = m.outCards, m.outChoice
		return v
	}
	out := withComputedMana(v)
	m.ok = true
	m.inCards, m.inChoice = v.Battlefield.Cards, v.PendingChoices
	m.outCards, m.outChoice = out.Battlefield.Cards, out.PendingChoices
	return out
}

// sameSlice reports whether a and b are the same slice: one array, the
// same start and the same length.
func sameSlice[T any](a, b []T) bool {
	if len(a) != len(b) || cap(a) != cap(b) {
		return false
	}
	return len(a) == 0 || &a[0] == &b[0]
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
