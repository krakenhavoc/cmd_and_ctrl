package game

import "github.com/google/uuid"

// saga_final_chapter.go: which Saga a resolving final chapter ability is of
// (#9366).

// FinalChapterSaga is the Saga whose final chapter ability is resolving.
type FinalChapterSaga struct {
	// Controller controls the Saga, or controlled it as it left.
	Controller uuid.UUID
	// ManaValue is its mana value now, or as it left.
	ManaValue int
}

// ResolvingFinalChapterForEffect is the Saga whose FINAL chapter ability
// (CR 714.2e) is the ability resolving now, when itemID names it. It is the
// read behind "whenever the final chapter ability of a Saga you control
// resolves" (Tom Bombadil, Narci).
//
// A Saga that has left the battlefield is read as it last existed there
// (CR 608.2h), not as the card in its new zone: a Copy Enchantment that was
// a Saga is Copy Enchantment again in the graveyard, and a token is nowhere.
// A chapter ability with no permanent behind it (a copy made from an exiled
// Saga card, CopyChapterAbilityOfCardForEffect) is read off its card.
//
// False for a spell, for an ability that is no chapter ability, and for a
// chapter that is not the last. Caller must hold g.mu in write mode.
func (g *Game) ResolvingFinalChapterForEffect(itemID uuid.UUID) (FinalChapterSaga, bool) {
	tc, ok := g.ResolvingAbilityTriggerForEffect(itemID)
	if !ok || tc.Event.Kind != EventSagaChapter {
		return FinalChapterSaga{}, false
	}
	saga, out, ok := g.sagaOfChapterLocked(tc)
	if !ok || !IsSaga(saga) {
		return FinalChapterSaga{}, false
	}
	if final := SagaFinalChapter(saga); final <= 0 || tc.Event.Amount != final {
		return FinalChapterSaga{}, false
	}
	return out, true
}

// sagaOfChapterLocked is the object a chapter event was about, with who
// controls it and its mana value. Caller must hold g.mu in write mode.
func (g *Game) sagaOfChapterLocked(tc TriggerContext) (Card, FinalChapterSaga, bool) {
	if info, ok := g.lastKnownPermanentLocked(tc.Object.Ref()); ok && info.Copiable != nil {
		var saga Card
		saga.InstanceID = tc.Event.CardID
		saga.setPrintedValues(info.Copiable.Clone())
		saga.Controller = info.Controller
		saga.effective = &info.Characteristic
		return saga, FinalChapterSaga{Controller: info.Controller, ManaValue: info.ManaValue}, true
	}
	saga, ok := g.LookupCardForEffect(tc.Event.CardID)
	if !ok {
		return Card{}, FinalChapterSaga{}, false
	}
	out := FinalChapterSaga{Controller: tc.Event.Actor, ManaValue: saga.ManaValue()}
	if findBattlefieldCard(g, saga.InstanceID) != nil {
		out.Controller = saga.Controller
	}
	return saga, out, true
}
