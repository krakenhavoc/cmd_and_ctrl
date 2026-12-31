package game

import "github.com/google/uuid"

// library_rows_footprint.go — four combat-damage clauses that work on a
// library or a hand, read for the trigger-order check (#8742): a look at
// the top cards that takes one, a "you may search", an exile off the top
// of every library, and "you may draw a card. If you do, discard a card
// unless this creature entered this turn".
//
// Each touches the libraries it names beyond a draw, so it ties with a
// draw, a mill, a scry or a shuffle of the same library. Each shows a
// player cards that were hidden, so all four are left out of
// footprintReveals' list on purpose, which counts them as revealing: a
// "you may", or a pick, in the same batch still asks. The three that pick
// are left out of footprintDecides' list too, and mark their item as
// decided while it resolves (triggerAccess.optional), so another item that
// shows a hidden card asks. None of them is in graveyardOnlyGrows,
// footprintSparesGraveyard or the two foldable lists: no card needs that
// yet, and leaving a kind out only asks more.

const (
	// FootprintDigToHand: the item's controller looks at the top N cards
	// of their library, puts one of them into their hand and the rest on
	// the bottom in any order (Dragonlord Ojutai).
	FootprintDigToHand FootprintKind = "dig_to_hand"
	// FootprintDigRevealToHand: the item's controller looks at the top N
	// cards of their library, may reveal one that fits the clause's filter
	// and put it into their hand, and puts the rest on the bottom in a
	// random order (Floriferous Vinewall, #9903). It is FootprintDigToHand
	// with a "may" and a reveal; the random order reorders only that
	// player's library, which beyondDraw already holds.
	FootprintDigRevealToHand FootprintKind = "dig_reveal_to_hand"
	// FootprintMaySearchToHand: the item's controller may search their
	// library for a card, reveal it, put it into their hand, then shuffle
	// (Higure, the Still Wind). Refused while something changes how a
	// library is searched, or while a card in that player's library or
	// hand can be cast during a search (plainSearchLocked).
	FootprintMaySearchToHand FootprintKind = "may_search_to_hand"
	// FootprintExileTopEachPlayer: the top N cards of each player's
	// library are exiled, and the item's controller may play from among
	// them later (Nashi, Moon Sage's Scion). It is
	// FootprintDamagedPlayerExilesTop for every player still in the game.
	// The permission names only the cards exiled.
	FootprintExileTopEachPlayer FootprintKind = "exile_top_each_player"
	// FootprintMayDrawDiscardUnlessEntered: the item's controller may draw
	// a card, and if they do, discards a card unless the item's source
	// entered this turn (Moon-Circuit Hacker). A source that has entered
	// this turn has done so for the rest of the turn, so the step is then
	// a "you may draw a card" and is read as one. Otherwise the source is
	// read, since a new entry would change the answer, and the discard is
	// read under FootprintDamagedPlayerDiscards' rule: only while every
	// card in the player's hand and library is one a discard moves to the
	// graveyard and nothing more (discardPoolInertLocked).
	FootprintMayDrawDiscardUnlessEntered FootprintKind = "may_draw_discard_unless_entered"
	// FootprintMillMayTakeToHand: the item's controller mills N cards, then
	// may put one card from among them into their hand (Six's "mill three
	// cards. You may put a land card from among them into your hand",
	// #10346). It is FootprintMill and FootprintDigRevealToHand's pick: the
	// milled cards are public, the pick is among them, and the card it
	// takes leaves the graveyard for the hand, so a graveyard count can
	// fall (it is not one of graveyardOnlyGrows) and a hand size can rise.
	FootprintMillMayTakeToHand FootprintKind = "mill_may_take_to_hand"
)

// addLibraryRowStepLocked reads one of this file's steps into a, or reports
// that the check can't describe it on this board.
//
// Caller must hold g.mu.
func (g *Game) addLibraryRowStepLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	you := t.Controller
	p := g.playerByIDLocked(you)
	if p == nil || p.Eliminated {
		return false
	}
	switch s.Kind {
	case FootprintDigToHand:
		if s.N <= 0 {
			return false
		}
		a.takesFromLibrary(you)
		a.picks = true
		a.emit(EventCardsChosen, EventZoneMove)
	case FootprintDigRevealToHand:
		if s.N <= 0 {
			return false
		}
		a.takesFromLibrary(you)
		a.picks = true
		a.emit(EventCardsChosen, EventRevealCards, EventZoneMove)
	case FootprintMaySearchToHand:
		if !g.plainSearchLocked(p) {
			return false
		}
		a.takesFromLibrary(you)
		a.emit(EventSearchLibrary, EventLibraryShuffled, EventRevealCards, EventZoneMove)
	case FootprintExileTopEachPlayer:
		for _, q := range g.Seats {
			if q != nil && !q.Eliminated {
				a.cards[q.ID] = true
				a.beyondDraw[q.ID] = true
			}
		}
		a.emit(EventZoneMove)
	case FootprintMillMayTakeToHand:
		if s.N <= 0 {
			return false
		}
		a.takesFromLibrary(you)
		a.picks = true
		a.graveyardFeed = true
		a.emit(EventMill, EventCardsChosen, EventZoneMove)
	case FootprintMayDrawDiscardUnlessEntered:
		a.optional = true
		a.cards[you] = true
		a.draws[you]++
		a.emit(EventDrawCard)
		if g.EnteredThisTurn(t.SourceCardID) {
			a.readAs = []FootprintStep{{Kind: FootprintDraw, N: 1}}
			return true
		}
		if !g.discardPoolInertLocked(p) {
			return false
		}
		a.reads[t.SourceCardID] = true
		a.beyondDraw[you] = true
		a.handMoves[you] |= lifeDown
		a.graveyardFeed = true
		a.emit(EventDiscardCard, EventZoneMove)
	default:
		return false
	}
	return true
}

// takesFromLibrary records a card player p picks out of their library as the
// item resolves and puts into their hand.
func (a *triggerAccess) takesFromLibrary(p uuid.UUID) {
	a.cards[p] = true
	a.beyondDraw[p] = true
	a.handMoves[p] |= lifeUp
	a.optional = true
}

// plainSearchLocked reports whether p searching their own library does only
// that. Nothing in play takes the search over, narrows it or stops it
// (Opposition Agent, Aven Mindcensor, Leonin Arbiter), and p holds no card
// they could cast while searching (Panglacial Wurm, CR 608.2g): a spell cast
// partway through the batch goes on the stack above the items still waiting.
// The library and the hand are read together, as discardPoolInertLocked
// reads them, so the prompt says nothing about which of them holds the card.
//
// Caller must hold g.mu.
func (g *Game) plainSearchLocked(p *Player) bool {
	zones := []*Zone{g.Battlefield}
	for _, q := range g.Seats {
		if q != nil {
			zones = append(zones, q.Emblems)
		}
	}
	for _, z := range zones {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			d := catalogDef(catalogAbilityKeyOf(&z.Cards[i]))
			if d == nil {
				continue
			}
			if d.ControlsOpponentsSearches || d.OpponentsSearchTopN > 0 || d.OpponentsCantSearchLibraries ||
				d.PlayersCantSearchLibraries || d.OpponentsCantCauseSearch {
				return false
			}
		}
	}
	for _, z := range []*Zone{p.Library, p.Hand} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			if castsWhileSearchingLibrary(*c) || reverseMiracleCost(c) != "" {
				return false
			}
		}
	}
	return true
}
