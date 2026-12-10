package game

import (
	"errors"
	"slices"

	"github.com/google/uuid"
)

// search_activate.go — S10-17 (#6479): "Activate only while searching
// your library." (Panglacial Shinobi's library ninjutsu.)
//
// The activation twin of search_cast.go. A row marked
// ActivatedAbility.WhileSearchingLibrary functions from its owner's
// library, and is open exactly while search_cast's window is: the owner
// is answering an open, begun search_library prompt over their own
// library (openLibrarySearchLocked), and the card is one the search can
// see (searchableLibraryCards: an opponent's Aven Mindcensor narrows it).
// Every search here happens while a spell or ability resolves, when no
// player holds priority, so the activation is made without it, as the
// card's own text allows (the rule search_cast.go reads from CR 608.2g
// for a cast). It is the ordinary catalog activation
// (activateCatalogAbilityLocked): costs, targets and payment are the
// existing ones, and the ability goes on the stack above the resolving
// item. The search goes on; the card stays in the library until the
// ability resolves, so a search that takes it leaves the ability nothing
// to do (CR 608.2b).
//
// The cost "Shuffle an unblocked attacker you control into its owner's
// library" is ReturnToHandCost.ShuffleIntoLibrary, paid here. A card
// shuffled into the library being searched is a card in it (CR 701.23a:
// the search looks at all cards in the zone), so when the open search's
// own criteria admit it, it joins the prompt's candidates.

// ErrNotSearchingLibrary refuses a "while searching your library"
// activation when no such search is open, or the card is not one it can
// see.
var ErrNotSearchingLibrary = errors.New("game: this ability can be activated only while you're searching your library")

// searchActivationOpenLocked reports whether `player` may activate a
// WhileSearchingLibrary row of `card`, which is in `zone`, right now.
// Caller must hold g.mu.
func (g *Game) searchActivationOpenLocked(player uuid.UUID, card Card, zone ZoneKind) bool {
	if zone != ZoneLibrary || card.Owner != player || g.openLibrarySearchLocked(player) == nil {
		return false
	}
	p := g.playerByIDLocked(player)
	if p == nil {
		return false
	}
	return slices.ContainsFunc(g.searchableLibraryCards(player, p.Library.Cards), func(c Card) bool {
		return c.InstanceID == card.InstanceID
	})
}

// SearchActivation is one row the searcher may activate while searching:
// the card in their library and the row's index among its activated
// abilities (the index activate_ability names), with its label.
type SearchActivation struct {
	CardID uuid.UUID
	Index  int
	Label  string
	// ReturnOptions are the permanents the row's return or shuffle cost
	// may name (an unblocked attacker the searcher controls), each one
	// way to pay it; nil for a row with no such cost.
	ReturnOptions []uuid.UUID
}

// SearchActivatableLocked lists the WhileSearchingLibrary rows `player`
// may activate right now, in library order. Nil when no search is open.
// Whether the cost can be paid is the activation's own question (an
// unblocked attacker to shuffle, the mana); the list is the window.
// Caller must hold g.mu.
func (g *Game) SearchActivatableLocked(player uuid.UUID) []SearchActivation {
	if g.openLibrarySearchLocked(player) == nil {
		return nil
	}
	p := g.playerByIDLocked(player)
	if p == nil {
		return nil
	}
	var out []SearchActivation
	for _, c := range g.searchableLibraryCards(player, p.Library.Cards) {
		rows, _ := activatedAbilityRows(&c, true)
		for i, ab := range rows {
			if ab.WhileSearchingLibrary && AbilityFunctionsFromZone(ab, ZoneLibrary) {
				a := SearchActivation{CardID: c.InstanceID, Index: i, Label: ab.Label}
				if rc := ab.Cost.ReturnToHand; !rc.Empty() {
					a.ReturnOptions = g.ReturnToHandOptionsForEffect(player, c.InstanceID, rc)
				}
				out = append(out, a)
			}
		}
	}
	return out
}

// ActivateWhileSearching activates row `index` of `cardID`, in `player`'s
// library, during the open search prompt `choiceID` (S10-17). Refused
// with nothing paid when the prompt is not that player's open library
// search, or the row is not one they may activate now. Caller must NOT
// hold g.mu.
func (g *Game) ActivateWhileSearching(player, choiceID, cardID uuid.UUID, index int, params ActivateAbilityParams) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	c := g.openLibrarySearchLocked(player)
	if c == nil || c.ID != choiceID {
		return ErrPendingChoiceNotFound
	}
	if !slices.ContainsFunc(g.SearchActivatableLocked(player), func(a SearchActivation) bool {
		return a.CardID == cardID && a.Index == index
	}) {
		return ErrNotSearchingLibrary
	}
	return g.activateCatalogAbilityLocked(player, cardID, index, params)
}

// payShuffleIntoLibraryCostLocked pays a ShuffleIntoLibrary cost: each
// named permanent (validated as a return's picks) is put into its owner's
// library, which is then shuffled. It returns what the first was
// attacking, read before it moves, as the return payer does (ninjutsu's
// entry reads it). Caller must hold g.mu.
func (g *Game) payShuffleIntoLibraryCostLocked(playerID, sourceID uuid.UUID, ids []uuid.UUID) (uuid.UUID, error) {
	var attacking uuid.UUID
	for _, id := range ids {
		c := findBattlefieldCard(g, id)
		if c == nil {
			continue
		}
		if attacking == uuid.Nil {
			attacking = c.AttackingTarget
		}
		owner := c.Owner
		if _, err := g.routeCardToZoneLocked(zoneRoute{
			CardID:        id,
			Dst:           ZoneLibrary,
			Actor:         playerID,
			Source:        sourceID,
			Cause:         MoveCause{Kind: MoveCauseCost, Controller: playerID},
			MustSettleNow: true,
		}); err != nil {
			return attacking, err
		}
		p := g.playerByIDLocked(owner)
		g.shuffleLibraryLocked(p, "")
		g.joinOpenSearchLocked(owner, p)
	}
	return attacking, nil
}

// joinOpenSearchLocked keeps an open search of `owner`'s library whole
// after a card was shuffled into it: the shuffle clears what the searcher
// knew of the library, so the candidates are marked known again, and a
// card now in the library that the prompt recorded as one the search
// admits (SearchAdmitsShuffled, judged as the search opened) joins it. The
// queue entry is replaced, not written through, as settleSearchCastLocked
// does. Caller must hold g.mu.
func (g *Game) joinOpenSearchLocked(owner uuid.UUID, p *Player) {
	c := g.openLibrarySearchLocked(owner)
	if c == nil || p == nil {
		return
	}
	next := *c
	next.SearchCards = slices.Clone(c.SearchCards)
	for _, card := range g.searchableLibraryCards(owner, p.Library.Cards) {
		if slices.Contains(c.SearchAdmitsShuffled, card.InstanceID) && !slices.Contains(next.SearchCards, card.InstanceID) {
			next.SearchCards = append(next.SearchCards, card.InstanceID)
		}
	}
	var library []uuid.UUID
	for _, id := range next.SearchCards {
		if p.Library.Contains(id) {
			library = append(library, id)
		}
	}
	g.markSearchCandidatesKnownLocked(owner, p, library)
	queue := slices.Clone(g.PendingChoices)
	queue[0] = &next
	g.PendingChoices = queue
}

// searchAdmitsShuffledLocked is PendingChoice.SearchAdmitsShuffled for a
// search about to open: when the searcher searches their own library and
// it holds a row they may activate while searching it, each nontoken
// permanent they own (the only cards a library ninjutsu shuffle can put
// into it, CR 111.7: a token ceases to exist) judged against the search's
// predicate as the card it would be in the library: its printed self,
// untapped, with no counters, face up and attacking nothing, as the leave
// path makes it. Nil for every other search. Caller must hold g.mu.
func (g *Game) searchAdmitsShuffledLocked(spec SearchLibrarySpec, p *Player) []uuid.UUID {
	if p == nil || spec.Player != p.ID || !g.libraryHoldsSearchActivationLocked(p) {
		return nil
	}
	var out []uuid.UUID
	for i := range g.Battlefield.Cards {
		c := g.Battlefield.Cards[i]
		if c.Owner != p.ID || c.IsToken() {
			continue
		}
		form := libraryFormOf(c)
		if spec.Pred == nil || spec.Pred(form) {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// libraryHoldsSearchActivationLocked reports whether `p`'s library holds a
// card with a row activatable while searching it. Caller must hold g.mu.
func (g *Game) libraryHoldsSearchActivationLocked(p *Player) bool {
	for i := range p.Library.Cards {
		rows, _ := activatedAbilityRows(&p.Library.Cards[i], true)
		for _, ab := range rows {
			if ab.WhileSearchingLibrary {
				return true
			}
		}
	}
	return false
}

// libraryFormOf is `c` as the card it becomes in a library: its own
// printed values (a copy effect ends, restorePrintedSelf), face up,
// untapped, with no counters, no layered or zone-layered characteristics
// and attacking nothing.
func libraryFormOf(c Card) Card {
	c.restorePrintedSelf()
	if c.FaceDown {
		c.ClearFaceDown()
	}
	c.Tapped = false
	c.Counters = nil
	c.AttackingTarget = uuid.Nil
	c.effective = nil
	c.zoneLayered = nil
	return c
}
