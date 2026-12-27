package heuristic

import (
	"slices"
	"sync"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opaque_rider_mana.go is Config.DropOpaqueRiderMana (#8121): a mana row
// of the bot's own that the engine's auto-tapper never plans adds no mana.
//
// The bot pays only through the auto-tapper, which leaves some rows out of
// every plan: a rider it cannot read (Hourglass of the Lost's "{T}: Add
// {W}. Put a time counter on this artifact.") or a cost or output that is
// the player's to decide (Spectral Searchlight's chosen player). The cast
// gate counts nothing from them, so a cast that needs one is never
// offered, and the bot never floats mana by hand. The view showed
// Hourglass's row as a plain {T} row, and seed 10010503 planned Hourglass
// of the Lost, then Aethersphere Harvester with the Hourglass's {W} as its
// third mana. The Harvester was never offered, and the bot passed with two
// lands up.
//
// The server marks such a row `auto_tap_skips`, from the test the tapper
// itself makes (game.AutoTapNeverPlansRow). The policy reads it as
// AddsNoMana, which every reader of the mana model already leaves out: the
// turn plan, ManaKeep's reserve and #8821's, the ramp price, the mulligan.
// The row itself stays. Taking it away would make Glittering Stockpile,
// whose other row sacrifices it, a one-shot to #8839's rule, and a land
// with no rows reads as a fetch.
//
// Only the bot's own cards change. A person may tap an opponent's by hand,
// so their open mana still counts it.

// withoutUnplannedMana is v with every auto_tap_skips row of seat's own
// cards reading as one that adds no mana: on the battlefield, in its hand
// and command zone, and on the pending choices' options. The view is
// copied only where a row changes.
func withoutUnplannedMana(v protocol.GameView, seat string, m *unplannedManaMemo) protocol.GameView {
	if cards, ok := m.battlefield(v.Battlefield.Cards, seat); ok {
		v.Battlefield.Cards = cards
	}
	for i := range v.Seats {
		if v.Seats[i].ID != seat {
			continue
		}
		hand, inHand := cardsWithoutUnplannedMana(v.Seats[i].Hand.Cards, seat)
		cmd, inCmd := cardsWithoutUnplannedMana(v.Seats[i].Command.Cards, seat)
		if inHand || inCmd {
			v.Seats = slices.Clone(v.Seats)
		}
		if inHand {
			v.Seats[i].Hand.Cards = hand
		}
		if inCmd {
			v.Seats[i].Command.Cards = cmd
		}
		break
	}
	var choices []protocol.PendingChoiceView
	for i := range v.PendingChoices {
		cards, ok := cardsWithoutUnplannedMana(v.PendingChoices[i].Options, seat)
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

// cardsWithoutUnplannedMana is cards with seat's auto_tap_skips rows
// reading as AddsNoMana, and whether any changed. The input is never
// written.
func cardsWithoutUnplannedMana(cards []protocol.CardView, seat string) ([]protocol.CardView, bool) {
	var out []protocol.CardView
	for i := range cards {
		c := &cards[i]
		if c.Controller != seat && (c.Controller != "" || c.Owner != seat) {
			continue
		}
		if !slices.ContainsFunc(c.ManaAbilities, func(ab protocol.ManaAbilityView) bool { return ab.AutoTapSkips && !ab.AddsNoMana }) {
			continue
		}
		if out == nil {
			out = slices.Clone(cards)
		}
		rows := slices.Clone(c.ManaAbilities)
		for j := range rows {
			rows[j].AddsNoMana = rows[j].AddsNoMana || rows[j].AutoTapSkips
		}
		out[i].ManaAbilities = rows
	}
	return out, out != nil
}

// unplannedManaMemo keeps the last battlefield copy and the seat it was
// made for, as computedManaMemo does and for its reason: the runner hands
// one view to every hook of a window. Safe for concurrent use.
type unplannedManaMemo struct {
	mu   sync.Mutex
	seat string
	in   []protocol.CardView
	out  []protocol.CardView
	ok   bool
}

func (m *unplannedManaMemo) battlefield(cards []protocol.CardView, seat string) ([]protocol.CardView, bool) {
	if len(cards) == 0 {
		return nil, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.seat != seat || len(m.in) != len(cards) || &m.in[0] != &cards[0] {
		out, ok := cardsWithoutUnplannedMana(cards, seat)
		m.seat, m.in, m.out, m.ok = seat, cards, slices.Clip(out), ok
	}
	return m.out, m.ok
}
