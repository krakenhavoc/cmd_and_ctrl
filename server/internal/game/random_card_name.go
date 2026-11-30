package game

import (
	"sort"
	"strings"

	"github.com/google/uuid"
)

// random_card_name.go — "choose a random nonland Magic card name … you may
// cast a copy of a spell with that name" (Discord, Lord of Disharmony; S82
// seam, #5458; ADR 0099's 2026-11-30 amendment).
//
//	201.4  If an effect instructs a player to choose a card name, the player
//	       must choose the name of a card in the Oracle card reference.
//	707.13 One card (Garth One-Eye) instructs a player to create a copy of a
//	       card defined by name rather than by indicating an object to be
//	       copied. To do so, the player uses the Oracle card reference to
//	       determine the characteristics of the copy and creates the copy
//	       outside of the game.
//
// THE POOL (the owner's decision, 2026-11-30): the name is chosen at random
// from every nonland card the C2 catalog implements, so the copy is always a
// card the engine can cast. The engine holds no card reference, so the server
// wires the pool in at boot from the card database (CatalogNonlandCardNames,
// deck.Collection), as it wires Spy Kit's names (all_names.go). A pool entry
// is a name a player could choose (CR 201.4b-d): a card's name, a split
// card's half, or a castable face of a multi-face card; a face whose type is
// land is not an entry.
//
// THE COPY is Garth One-Eye's (named_card_copy.go): built from the database's
// record of the card, outside the game in the player's own container, offered
// through a ScopeCards permission over it. What differs is the window and the
// payment: the copy may be cast at its own timing until the player's next end
// step, mana of any type may be spent to cast it (CastPermission.AnyType), the
// permission opens only the named face (Faces), and its follow-up runs when it
// is cast. A copy not cast by then ceases to exist (CR 704.5e, the card-copy
// sweep), as Garth's does.

// CatalogNonlandCardNames lists the random-name pool: every name of a nonland
// card the catalog implements, sorted. Wired by the server from the card
// database (deck.Collection.CatalogNonlandCardNames); nil in a bare engine,
// where the pool is empty. A package hook, never a field of Game.
var CatalogNonlandCardNames func() []string

// ChooseRandomCatalogNonlandNameForEffect picks a name from the pool at
// random from the game's pick stream, so a seeded game picks the same name on
// every run. "" when the pool is empty.
//
// Caller must hold g.mu (write).
func (g *Game) ChooseRandomCatalogNonlandNameForEffect() string {
	if CatalogNonlandCardNames == nil {
		return ""
	}
	pool := CatalogNonlandCardNames()
	if len(pool) == 0 {
		return ""
	}
	if !sort.StringsAreSorted(pool) {
		pool = append([]string(nil), pool...)
		sort.Strings(pool)
	}
	return pool[g.randForLocked(rngStream{kind: rngStreamPick}).IntN(len(pool))]
}

// RandomNameCopyOffer is what CopyNamedFromCollectionUntilYourNextEndStep
// is handed.
type RandomNameCopyOffer struct {
	// Player creates, owns and may cast the copy.
	Player uuid.UUID
	// Source and SourceName are the card whose ability makes the offer.
	Source     uuid.UUID
	SourceName string
	// FollowUp runs when the copy is cast through this offer ("If you cast
	// a spell this way, …"), told FollowUpObject.
	FollowUp       CastFollowUpKey
	FollowUpObject ObjectRef
}

// CopyNamedFromCollectionUntilYourNextEndStepForEffect creates, outside the
// game, a copy of the card the database names `name` for offer.Player, who
// owns it, and lets them cast it until their next end step for its own costs,
// spending mana of any type (CR 707.13). It answers the copy's ID, or
// ErrNotConjurable when no card has that name and ErrPlayerNotFound for a
// player not in the game.
//
// Caller must hold g.mu (write).
func (g *Game) CopyNamedFromCollectionUntilYourNextEndStepForEffect(offer RandomNameCopyOffer, name string) (uuid.UUID, error) {
	p := g.playerByIDLocked(offer.Player)
	if p == nil || p.Eliminated {
		return uuid.Nil, ErrPlayerNotFound
	}
	if OutsideCollection == nil {
		return uuid.Nil, ErrNotConjurable
	}
	template, ok := OutsideCollection.Named(name)
	if !ok {
		return uuid.Nil, ErrNotConjurable
	}
	cp := g.newCardCopyLocked(template, p.ID)
	cp.AddKnower(p.ID)
	if p.Sideboard == nil {
		p.Sideboard = newZone(ZoneOutside, p.ID)
	}
	p.Sideboard.PushTop(cp)
	perm := CastPermission{
		Player:     p.ID,
		Zone:       ZoneOutside,
		Duration:   g.UntilYourNextEndStepDuration(p.ID),
		Timing:     TimingNormal,
		CastOnly:   true,
		AnyType:    true,
		Faces:      namedFaces(cp, name),
		FollowUp:   offer.FollowUp,
		Source:     offer.Source,
		SourceName: offer.SourceName,
		Label:      offer.SourceName + " — cast a copy of " + name,
	}
	if offer.FollowUpObject.ID != uuid.Nil {
		ref := offer.FollowUpObject
		perm.FollowUpObject = &ref
	}
	g.GrantCastPermissionToCardsForEffect(perm, []Card{cp})
	return cp.InstanceID, nil
}

// namedFaces is the face a copy is cast as when the chosen name is one face
// of a multi-face card (a split card's half, an adventure, a modal
// double-faced card's back, CR 201.4b-d); nil when the name is the card's
// own, which leaves the card's own castable faces to decide.
func namedFaces(c Card, name string) []int {
	if strings.EqualFold(strings.TrimSpace(c.Name), strings.TrimSpace(name)) {
		return nil
	}
	for i, f := range c.Faces {
		if strings.EqualFold(strings.TrimSpace(f.Name), strings.TrimSpace(name)) {
			return []int{i}
		}
	}
	return nil
}
