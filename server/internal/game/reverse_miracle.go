package game

import "github.com/google/uuid"

// reverse_miracle.go — Sunimret's keyword (S9-13, #6479): "Reverse miracle
// {B} (If this card is on the bottom of your library as you begin
// searching it, you may cast it by paying its reverse miracle cost.)"
//
// It rides on the cast-while-searching window of search_cast.go (#6216):
// the searcher has an open, begun search_library prompt over their own
// library, and CR 608.2g lets them cast a spell during that resolution
// because the card's text says so. Two differences:
//
//   - Which card: only the card that was the bottom card of the library
//     as the search began (PendingChoice.SearchLibraryBottom, recorded as
//     the prompt opened), and only while it is still in that library.
//   - Which cost: only the reverse miracle cost, an alternative cost
//     (CR 118.9) under AltCostKeyReverseMiracle. castWhileSearchingLocked
//     names it whatever the client sent, and the card's AlternativeCost
//     entry is available only in this window (ReverseMiracleCastOpen), so
//     a reverse miracle card cast from anywhere else costs its mana cost.
//
// Plain data on the catalog row (CardDef.ReverseMiracleCost) and one
// recorded card ID on the prompt; no new hook.

// AltCostKeyReverseMiracle is the alternative cost a reverse miracle card
// is cast for while its owner searches their library. On-disk value.
const AltCostKeyReverseMiracle = "reverse-miracle"

// reverseMiracleCost is `c`'s catalog reverse miracle cost, or "".
func reverseMiracleCost(c *Card) string {
	if d := catalogDef(catalogKeyOf(c)); d != nil {
		return d.ReverseMiracleCost
	}
	return ""
}

// searchLibraryBottomLocked is the bottom card of the searcher's own
// library as a search prompt opens, or uuid.Nil. Caller must hold g.mu.
func searchLibraryBottomLocked(spec SearchLibrarySpec, p *Player) uuid.UUID {
	if p == nil || p.Library == nil || p.Library.Size() == 0 || spec.libraryOwnerID() != spec.Player {
		return uuid.Nil
	}
	return p.Library.Cards[0].InstanceID
}

// reverseMiracleSearchCastLocked reports whether `c`, a card in `player`'s
// library, may be cast for its reverse miracle cost in the search prompt
// `choice`: it has the keyword and was the library's bottom card as the
// search began. Caller must hold g.mu.
func reverseMiracleSearchCastLocked(choice *PendingChoice, c Card) bool {
	return choice != nil && choice.SearchLibraryBottom != uuid.Nil &&
		choice.SearchLibraryBottom == c.InstanceID && reverseMiracleCost(&c) != ""
}

// ReverseMiracleCastOpen is the reverse miracle AlternativeCost's
// SpellCondition: `spell`, still in the zone it is cast from, is the card
// the open library search of `controller` began with at the bottom. A
// reverse miracle card's entry is written
//
//	game.AlternativeCost{Key: game.AltCostKeyReverseMiracle, ManaCost: "{B}",
//		SpellCondition: game.ReverseMiracleCastOpen}
//
// Caller must hold g.mu.
func ReverseMiracleCastOpen(g *Game, controller uuid.UUID, spell *Card) bool {
	if spell == nil || spell.Owner != controller {
		return false
	}
	choice := g.openLibrarySearchLocked(controller)
	if choice == nil || !reverseMiracleSearchCastLocked(choice, *spell) {
		return false
	}
	p := g.playerByIDLocked(controller)
	return p != nil && p.Library.Contains(spell.InstanceID)
}
