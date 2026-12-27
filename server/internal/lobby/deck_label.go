package lobby

// deck_label.go: what a seat's deck is called when its list had no name
// of its own (#9023), which is every pasted one.
//
// The deck library already names such a deck, after its commanders or
// its first card (fallbackDeckName). The seat takes the same name, so
// its row in seats, and the statistics read from it, say what the
// library says, also after the saved deck is deleted.
//
// WHO SEES IT. deck_name reaches every signed-in session through GET
// /games, and a seat's commanders must not (ADR 0212 owner decision 3).
// So a name made from the list is not put in SeatInfo.DeckName: it is
// kept in SeatInfo.deckLabel, which has no JSON name, and redactMetaFor
// copies it to deck_name only for the seat's own player and for a viewer
// it has just sent that seat's commanders to. A deck of a format with no
// commander is labelled with one of its cards, so only its own player
// reads that.

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// fallbackDeckName names a list that carries no name, for a table of
// format f: the library's name for it.
func fallbackDeckName(list *deck.List, f game.Format) string {
	if !f.Spec().CommanderExpected {
		return constructedFallbackName(list)
	}
	return libraryFallbackName(list)
}

// SetUnnamedDeck is SetDeck for a list with no name of its own, under
// the label made from it.
func (l *Lobby) SetUnnamedDeck(gameID, playerID uuid.UUID, label string, cards []game.Card) (GameMeta, error) {
	return l.setDeck(gameID, playerID, "", label, cards)
}

// deckNameOnRecord is the seat's deck name for its row and for admins,
// whichever kind it is.
func (s SeatInfo) deckNameOnRecord() string {
	if s.DeckName != "" {
		return s.DeckName
	}
	return s.deckLabel
}

// readDeckName puts a seats row's deck_name back on s. The row does not
// say whether the name was made from the list, so a person's deck that
// is called exactly what a label would be is kept as one.
func (s *SeatInfo) readDeckName(idx *cards.Index, name string) {
	if !s.IsBot && looksLikeDeckLabel(idx, name) {
		s.DeckName, s.deckLabel = "", name
		return
	}
	s.DeckName, s.deckLabel = name, ""
}

// looksLikeDeckLabel reports whether name is card names joined by " / ",
// or a card name and "deck": the two forms fallbackDeckName makes.
func looksLikeDeckLabel(idx *cards.Index, name string) bool {
	if idx == nil || name == "" {
		return false
	}
	known := func(card string) bool {
		_, ok := idx.FindByName(card)
		return ok
	}
	if card, ok := strings.CutSuffix(name, " deck"); ok && known(card) {
		return true
	}
	for _, part := range strings.Split(name, " / ") {
		if !known(part) {
			return false
		}
	}
	return true
}

// withDeckLabels is meta with a labelled seat's deck_name filled in for
// a viewer who may read it. It runs after withSeatCommanders and
// withSecretCommanders, whose answer it follows, and like them copies
// the seats first.
func withDeckLabels(meta GameMeta, p auth.Principal, id uuid.UUID) GameMeta {
	seats := make([]SeatInfo, len(meta.Players))
	copy(seats, meta.Players)
	for i := range seats {
		s := &seats[i]
		if s.deckLabel != "" && (len(s.CommanderCards) > 0 || ownSeat(p, id, *s)) {
			s.DeckName = s.deckLabel
		}
	}
	meta.Players = seats
	return meta
}
