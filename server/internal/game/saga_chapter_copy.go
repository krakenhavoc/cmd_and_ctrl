package game

import "github.com/google/uuid"

// saga_chapter_copy.go — "Copy its chapter N ability" of a Saga CARD that
// is not on the battlefield (S82 GAP8b, #6479: The Many Deeds of
// Belzenlok, a Mystery Booster 2 playtest Saga: "Exile up to one target
// Saga card from a graveyard. Copy its chapter I ability.").
//
//	CR 707.10  "To copy a spell, activated ability, or triggered ability
//	           means to put a copy of it onto the stack … A copy of a
//	           spell or ability is controlled by the player under whose
//	           control it was put on the stack. … A copy of an ability is
//	           itself an ability."
//	CR 707.10b "A copy of an ability has the same source as the original
//	           ability."
//
// The ability copied is a catalog row of the card (its ChapterTrigger),
// never on the stack, so ability_copy.go's door — which copies a stack
// item and its choices — has nothing to copy from. The copy is instead
// the row itself, put on the stack the way a harvested trigger is
// (dispatchTriggerInstanceLocked): its targets are chosen as it goes on
// the stack (there were no choices to copy, so they are new, CR 707.10c),
// a clause with no legal target removes it (CR 603.3d), and its item
// names the card's catalog row (ADR 0041 P9), so a table waiting on it is
// a restore point. Its source is the card (CR 707.10b: the chapter
// ability is that card's), wherever it now is, and its controller is the
// player whose effect copied it, forced the way a reflexive trigger's is
// (triggerSourceLocked).
//
// It is not a trigger: nothing triggered, so no trigger doubler or
// suppressor is asked (the harvest's harvestMatchLocked is skipped) and
// no "once per batch" slot is spent. The Saga it came from does not count
// it as its own chapter ability on the stack (CR 704.5s reads the Saga on
// the battlefield, and this item's source is the card).

// CopyChapterAbilityOfCardForEffect puts a copy of chapter `chapter` of
// the Saga card `saga` onto the stack under `controller`'s control, one
// per declared row of that chapter, and reports how many it dispatched (a
// targeted copy with no legal target is then removed, CR 603.3d). `saga`
// is the card's value as the effect identified it; its current object is
// the source when it can still be found (the effect has usually just
// exiled it), its last value otherwise. A card with no such chapter
// copies nothing.
//
// Caller must hold g.mu in write mode (a resolving effect).
func (g *Game) CopyChapterAbilityOfCardForEffect(saga Card, controller uuid.UUID, chapter int) int {
	if chapter <= 0 || controller == uuid.Nil || CatalogTriggers == nil {
		return 0
	}
	source, lki := saga, saga.Effective()
	source.Controller = controller
	if g.findCardByIDLocked(saga.InstanceID) != nil {
		source, lki = g.triggerSourceLocked(saga.InstanceID, controller)
	}
	ev := Event{Kind: EventSagaChapter, CardID: source.InstanceID, Amount: chapter, Actor: controller}
	n := 0
	for _, t := range TriggersForCard(source) {
		if t.Chapter != chapter {
			continue
		}
		g.dispatchTriggerInstanceLocked(ev, source, lki, t, doublerRef{})
		n++
	}
	return n
}
