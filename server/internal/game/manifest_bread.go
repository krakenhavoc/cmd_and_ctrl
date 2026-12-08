package game

import (
	"slices"

	"github.com/google/uuid"
)

// manifest_bread.go — S82 GAP10 seam S10-21 (#6479): "manifests bread"
// (You're Toast!):
//
//	"(They look at the top two cards of their library and put one into
//	 their graveyard and the other onto the battlefield face down as a Food
//	 artifact with '{2}, {T}, Sacrifice this artifact: You gain 3 life.' It
//	 can't be turned face up. It's bread.)"
//
// Manifest dread's shape (manifest_dread_keyed.go, CR 701.62a) with a
// listed body (CR 708.2): the chosen card enters face down as a noncreature
// Food artifact whose only text is the Food token's ability row
// (FaceDownListing.TextKey) and which can't be turned face up
// (FaceDownListing.CantTurnFaceUp). The pick, the entry and the graveyard
// route are keyed, so a table waiting on any of them is a restore point.
// No new func reachable from Game.

// BreadFaceDownListing is the body a card manifested as bread has.
func BreadFaceDownListing() *FaceDownListing {
	return &FaceDownListing{
		Types:          []string{"Artifact"},
		Subtypes:       []string{"Food"},
		TextKey:        TokenKey("food"),
		CantTurnFaceUp: true,
	}
}

// ManifestBreadForEffect has `playerID` manifest bread. With one card in
// the library that card is manifested and none goes to the graveyard; with
// none nothing happens.
//
// Caller must hold g.mu in write mode (resolution frame).
func (g *Game) ManifestBreadForEffect(playerID, source uuid.UUID) error {
	if g.playerByIDLocked(playerID) == nil {
		return ErrPlayerNotFound
	}
	looked := g.LookAtTopOfLibraryForEffect(playerID, 2)
	switch len(looked) {
	case 0:
		return nil
	case 1:
		return g.finishManifestBreadLocked(playerID, source, looked, looked)
	}
	g.QueueChooseCardsForEffect(ChooseCardsPrompt{
		Chooser:  playerID,
		Source:   source,
		Question: "Manifest bread — put one onto the battlefield face down as a Food artifact; the other goes to your graveyard",
		Cards:    looked,
		Min:      1,
		Max:      1,
		Zone:     ZoneLibrary,
		ThenKey:  manifestBreadPick,
		Carry:    copyUUIDs(looked),
	})
	return nil
}

// manifestBreadPick is the pick's answer. An on-disk key.
var manifestBreadPick = RegisterChooseCardsThen("manifest-bread/pick", func(g *Game, r CardsChosen) error {
	picked := r.Picked
	if !r.Answered {
		picked = nil
	}
	if len(r.Carry) == 0 {
		return nil
	}
	return g.finishManifestBreadLocked(r.Chooser, r.Source, copyUUIDs(r.Carry), picked)
})

// finishManifestBreadLocked puts the chosen card onto the battlefield as
// bread, then the other into the graveyard.
//
// Caller must hold g.mu in write mode.
func (g *Game) finishManifestBreadLocked(playerID, source uuid.UUID, looked, picked []uuid.UUID) error {
	chosen := looked[0]
	if len(picked) > 0 && slices.Contains(looked, picked[0]) {
		chosen = picked[0]
	}
	var rest []uuid.UUID
	for _, id := range g.cardsInALibraryLocked(looked) {
		if id != chosen {
			rest = append(rest, id)
		}
	}
	entered := KeyedTail{Ref: manifestBreadEntered, Player: playerID, Source: source, Carry: rest}
	if len(g.cardsInALibraryLocked([]uuid.UUID{chosen})) == 0 {
		return entered.Run(g, nil)
	}
	return g.PutCardsFromLibraryOntoBattlefieldKeyedForEffect([]uuid.UUID{chosen},
		ZoneEntryOptions{Controller: playerID, FaceDown: FaceDownManifested, FaceDownListed: BreadFaceDownListing()}, entered)
}

// manifestBreadEntered sends the other card to the graveyard. An on-disk
// key.
var manifestBreadEntered = RegisterTail("engine/manifest-bread-entered", func(g *Game, o TailOutcome) error {
	t := o.Tail
	if len(t.Carry) == 0 {
		return nil
	}
	return g.routeAllKeyedLocked(zoneRoute{Dst: ZoneGraveyard, Actor: t.Player, Source: t.Source}, t.Carry, KeyedTail{})
})
