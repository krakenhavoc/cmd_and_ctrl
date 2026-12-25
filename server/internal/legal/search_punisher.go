package legal

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// search_punisher.go is #8236. A flash permanent that pays out when an
// opponent searches their library (game.PaysOnOpponentSearch: Wan Shi
// Tong, Librarian; Archivist of Oghma; Opposition Agent) is held for an
// opponent's tutor or fetch. Cast while the search is on the stack, it
// resolves first and is on the battlefield when the search happens (CR
// 405.5, 608.1): a card and a counter from Wan Shi Tong, the found card
// from the Agent. Once the search has resolved it gives nothing for it.
// The bot makes the play (#6696, Config.FlashBeforeSearch); this lets
// smart auto-pass stop the player for it too.
//
// Only the item on top counts. One buried under another item is offered
// again once it is on top, as #7906 and #7173 wait for a buried target,
// and nothing above it resolves the search first.

// oppSearchOnTop reports whether the stack's top item is an opponent's
// and searches its controller's library, as its declaration says (ADR
// 0126: no card text is read): a spell that declares SearchesLibrary, or
// an ability whose row declares Lands or Tutors (a fetch land, Evolving
// Wilds, Myriad Landscape). Two items sharing the top Seq name no top.
func oppSearchOnTop(g *game.Game, seat uuid.UUID) bool {
	var top *stackEntry
	tied := false
	entries := stackEntries(g)
	for i := range entries {
		e := &entries[i]
		if e.item == nil {
			continue
		}
		switch {
		case top == nil || e.item.Seq > top.item.Seq:
			top, tied = e, false
		case e.item.Seq == top.item.Seq:
			tied = true
		}
	}
	if top == nil || tied || top.controller == seat {
		return false
	}
	return entrySearchesOwnLibrary(g, *top)
}

// entrySearchesOwnLibrary is oppSearchOnTop's reading of one item. A
// tutor trigger that declares nothing (Ranger-Captain of Eos) is not read.
func entrySearchesOwnLibrary(g *game.Game, e stackEntry) bool {
	if e.spell() {
		return e.card != nil && game.CardPurposeOfPtr(e.card).SearchesLibrary
	}
	p, ok := e.item.AbilityPurpose(cardAnywhere(g, e.item.SourceCardID))
	return ok && (p.SearchesLibrary || p.Lands > 0 || p.Tutors > 0)
}

// searchPunisherVerdict is #8236 laid over a cast's verdict: a cast of a
// permanent that pays out on an opponent's search matches while an
// opponent's search is on top of the stack. Any other cast keeps v.
func (w *answerWindow) searchPunisherVerdict(card *game.Card, v *bool) *bool {
	if !w.oppSearchOnTop || card == nil || !card.IsPermanent() || !game.PaysOnOpponentSearch(card) {
		return v
	}
	yes := true
	return &yes
}
