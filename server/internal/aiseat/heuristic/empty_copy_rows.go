package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// empty_copy_rows.go — #7439 (#3615 judged42): Config.RefuseEmptyCopyRows.
//
// judged-ea036c30-2047-s1: the bot paid {3} and tapped Mimic Vat ("Create
// a token that's a copy of a card exiled with this artifact") with no card
// exiled with it, over a castable Arcane Signet. The row declares a token,
// so it was priced as one, and the resolution made nothing: with nothing
// linked to its source (CR 607.2a) there is nothing to copy.
//
// A row of the bot's own whose effect (the text after the cost, CR 602.1a)
// makes a copy of "a card exiled with this", "a card exiled with <its
// name>" or "the exiled card", and whose cost exiles nothing, is priced
// below the pass while no card in exile is exiled with its source
// (CardView.ExiledWith). A cost that exiles a card (Dollhouse of Horrors,
// The Miniaturizer) brings its own card, so it keeps its price. Mimic Vat,
// Soul Foundry, Prototype Portal, Reflection Net and Dermotaxi all link
// the card they copy, which is what ExiledWith shows.

// #7459: and a row that declares it only moves cards exiled with its
// source (PurposeView.NeedsExiledCard) is the same case. Currency
// Converter's "{T}: Put a card exiled with this artifact into its owner's
// graveyard" was tapped with none, for nothing.

// copiesNothingExiled reports that row, an activated row of the bot's own
// src, copies a card exiled with src, or only moves such cards, and none
// is.
func (st *state) copiesNothingExiled(src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	if src == nil || row == nil || src.Controller != st.me || st.view == nil {
		return false
	}
	if row.Purpose != nil && row.Purpose.NeedsExiledCard {
		return !st.hasExiledWith(src)
	}
	cost, effect, ok := strings.Cut(strings.ToLower(row.Label), ": ")
	if !ok || strings.Contains(cost, "exile") || !strings.Contains(effect, "copy of") {
		return false
	}
	name := strings.ToLower(src.Name)
	if !strings.Contains(effect, "exiled with this") && !strings.Contains(effect, "the exiled card") &&
		(name == "" || !strings.Contains(effect, "exiled with "+name)) {
		return false
	}
	return !st.hasExiledWith(src)
}

// hasExiledWith reports whether a card in exile is exiled with src.
func (st *state) hasExiledWith(src *protocol.CardView) bool {
	for i := range st.view.Exile.Cards {
		if st.view.Exile.Cards[i].ExiledWith == src.InstanceID {
			return true
		}
	}
	return false
}
