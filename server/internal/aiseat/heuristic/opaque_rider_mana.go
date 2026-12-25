package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opaque_rider_mana.go is Config.DropOpaqueRiderMana (#8121): a mana row
// the engine's auto-tapper never plans is no mana source to the bot.
//
// The auto-tapper leaves out a mana row whose rider declares nothing it
// can read (game.ManaAbilityShape.OpaqueRider): Hourglass of the Lost's
// "{T}: Add {W}. Put a time counter on this artifact.", Gemstone Mine's,
// and 47 catalog files in all. The cast gate counts no mana from it
// either, so a cast that needs it is never offered, and the engine offers
// no move that taps it by hand. The view showed it as a plain {T} row,
// so the turn plan, the mulligan's ramp count and the mana keep counted
// it. Seed 10010503 planned Hourglass of the Lost → Aethersphere
// Harvester with the Hourglass's {W} as the Harvester's third mana. The
// Harvester was never offered, and the bot passed with two lands up.
//
// The server marks such a row `auto_tap_skips`. With the switch on, the
// policy reads the view without those rows, on the battlefield, in every
// hand and command zone it can see and on the pending choices' options,
// so every reader of ManaAbilities sees the mana the engine will spend.
// Off is the arena's `heuristic-without:DropOpaqueRiderMana`.

// withoutOpaqueRiderMana is v with every auto_tap_skips mana row taken
// out. The view is copied only where a card changes; a board with no
// such row comes back as it is.
func withoutOpaqueRiderMana(v protocol.GameView) protocol.GameView {
	if cards, ok := cardsWithoutOpaqueRiderMana(v.Battlefield.Cards); ok {
		v.Battlefield.Cards = cards
	}
	var seats []protocol.PlayerView
	for i := range v.Seats {
		hand, inHand := cardsWithoutOpaqueRiderMana(v.Seats[i].Hand.Cards)
		cmd, inCmd := cardsWithoutOpaqueRiderMana(v.Seats[i].Command.Cards)
		if !inHand && !inCmd {
			continue
		}
		if seats == nil {
			seats = slices.Clone(v.Seats)
		}
		if inHand {
			seats[i].Hand.Cards = hand
		}
		if inCmd {
			seats[i].Command.Cards = cmd
		}
	}
	if seats != nil {
		v.Seats = seats
	}
	var choices []protocol.PendingChoiceView
	for i := range v.PendingChoices {
		cards, ok := cardsWithoutOpaqueRiderMana(v.PendingChoices[i].Options)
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

// cardsWithoutOpaqueRiderMana is cards with their auto_tap_skips rows
// taken out, and whether any card changed. The input is never written.
func cardsWithoutOpaqueRiderMana(cards []protocol.CardView) ([]protocol.CardView, bool) {
	var out []protocol.CardView
	for i := range cards {
		rows := cards[i].ManaAbilities
		if !slices.ContainsFunc(rows, func(ab protocol.ManaAbilityView) bool { return ab.AutoTapSkips }) {
			continue
		}
		if out == nil {
			out = slices.Clone(cards)
		}
		out[i].ManaAbilities = slices.DeleteFunc(slices.Clone(rows), func(ab protocol.ManaAbilityView) bool { return ab.AutoTapSkips })
	}
	return out, out != nil
}
