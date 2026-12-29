package game

import "strings"

// search_basic_land_footprint.go — "you may search your library for a
// basic land card, put it onto the battlefield tapped, then shuffle",
// read for the trigger-order check (#9891: Sword of the Animist's and
// Bitterthorn, Nissa's Animus's attack trigger).
//
// The step is FootprintMaySearchToHand's search with
// FootprintPutLandFromHand's entry. The search is the controller's own
// and plain (plainSearchLocked): nothing in play takes it over, narrows
// it, or lets a card be cast partway through. The land is one the check
// can't see in advance, so, as addPutLandFromHandLocked does, it reads
// every basic land in the library as the pool and describes the step only
// while each of them is one addPoolLandLocked can describe. The entry is
// one permanent under the controller whose type line holds every word of
// the pool's, tapped: a watcher of lands entering, of any permanent
// entering, or of the library still sees it, and so asks.

// FootprintMaySearchBasicLandTapped: the item's controller may search
// their library for a basic land card, put it onto the battlefield
// tapped, then shuffle. Refused while something changes how a library is
// searched or adds a card type on the battlefield, or while a basic land
// in the library is one the check can't describe.
const FootprintMaySearchBasicLandTapped FootprintKind = "may_search_basic_land_tapped"

// addSearchBasicLandTappedLocked reads a FootprintMaySearchBasicLandTapped
// step into a.
//
// Caller must hold g.mu.
func (g *Game) addSearchBasicLandTappedLocked(a *triggerAccess, t *StackItem) bool {
	you := t.Controller
	p := g.playerByIDLocked(you)
	if p == nil || p.Eliminated || !g.plainSearchLocked(p) || g.boardTypeChangesLocked().cardTypes {
		return false
	}
	a.cards[you] = true
	a.beyondDraw[you] = true
	// "You may": the search can be declined, and the land is picked.
	a.optional = true
	a.emit(EventSearchLibrary, EventLibraryShuffled)
	types := map[string]bool{}
	any := false
	if p.Library != nil {
		for i := range p.Library.Cards {
			c := &p.Library.Cards[i]
			if !c.IsLand() || !c.HasSupertype("Basic") {
				continue
			}
			any = true
			if !g.addPoolLandLocked(a, t, c) {
				return false
			}
			for _, w := range strings.Fields(c.TypeLine) {
				types[w] = true
			}
		}
	}
	if !any {
		// No basic land to find: the search finds nothing and shuffles.
		return true
	}
	a.lifeLoss[you] += a.entryLife
	line := make([]string, 0, len(types))
	for w := range types {
		if w != "—" {
			line = append(line, w)
		}
	}
	a.entries = append(a.entries, footprintEntry{controller: you, typeLine: poolTypeLine(line)})
	a.emit(EventETB, EventZoneMove)
	return true
}
