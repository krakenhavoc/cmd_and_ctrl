package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// heist.go — Heist (S7-05, #6479), the MTG Arena keyword action the
// Alchemy: Outlaws of Thunder Junction cards print: "heist target
// opponent's library" (Grenzo, Crooked Jailer; Thieving Aven; Weave the
// Nightmare).
//
// Heist is a digital-only action and the Comprehensive Rules have no rule
// for it (the pinned edition never says "heist"). Arena's reminder text is
// the definition: "Look at three random nonland cards in target opponent's
// library. Exile one of them face down and you may look at it for as long
// as it remains exiled. You may cast that card for as long as it remains
// exiled, and you may spend mana as though it were mana of any type to cast
// that spell." The two cards not exiled stay where they are: nothing is
// searched, revealed, shuffled or put on the bottom. A library with fewer
// than three nonland cards offers what it has; one with none offers
// nothing.
//
// The seam is the smallest one the engine allows, and it adds nothing to
// internal/game that a card stores:
//
//   - the random three are RandomLibraryCards (random_catalog_card.go, the
//     seek pick without its EventSeek: a heist is not a seek): ChooseAtRandomForEffect
//     over the nonland cards of the library, the keyed and persisted pick
//     stream (ADR 0054), so an undo or a restore replays the same three.
//     Two heists in one resolution ("heist target opponent's library
//     twice", Triumphant Getaway) draw from the stream one after the
//     other, the second after the first card has left the library;
//   - the heister looks at the three (a knower stamp on the library cards,
//     what a search prompt stamps) and picks one through the ordinary
//     keyed card pick (QueueChooseCardsForEffect), a restore point while it
//     is open. The two left behind are forgotten again once the pick is
//     made: Arena never tells the heister where in the library they are,
//     and a known top card would say so;
//   - the exile is the face-down exile with a cast permission (ADR 0066,
//     exile_play.go's ExileCardsFaceDownWithPermissionForEffect, Gonti,
//     Lord of Luxury's door): the heister is the card's one viewer, and the
//     permission is CastOnly ("cast", so a land never reaches it; heist
//     never offers one), for as long as the card stays in exile, with mana
//     of any type and colour (CR 609.4b's "as though it were mana of any
//     type").
//
// Heist is a step (an Applier), so a Do, ResolveSteps or ModeSteps walk
// waits for its pick before the next step runs (CR 608.2c): "discard a
// card, then heist" (Impetuous Lootmonger) and "heist ... twice" are two
// steps. The opponent is the item's legal player target, or the bullet's
// in a ModeSteps bullet; Player names one directly.

// Heist is "heist target opponent's library".
type Heist struct {
	// Player is the opponent whose library is heisted. Zero reads the
	// item's still-legal player target (the bullet's, inside ModeSteps).
	Player uuid.UUID
}

// HeistCount is how many random nonland cards a heist looks at.
const HeistCount = 3

// HeistPermissionLabel is the cast permission a heisted card carries.
const HeistPermissionLabel = "You may cast that card for as long as it remains exiled, and you may spend mana as though it were mana of any type to cast that spell"

// Apply looks at three random nonland cards and asks which one to exile.
func (h Heist) Apply(ctx *Context) error {
	victim := h.Player
	if victim == uuid.Nil {
		victim = heistVictim(ctx)
	}
	if victim == uuid.Nil {
		return nil
	}
	heister, source := ctx.Controller(), ctx.Source()
	looked := RandomLibraryCards(ctx, victim, SeekNonland, HeistCount)
	if len(looked) == 0 {
		return nil
	}
	if len(looked) == 1 {
		return heistExile(ctx.Game, heister, source, looked[0])
	}
	forget := heistLook(ctx.Game, heister, victim, looked)
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    heister,
		FromPlayer: victim,
		Source:     source,
		Question:   heistSourceName(ctx.Game, source) + " — heist: exile one of them face down",
		Cards:      looked,
		Min:        1,
		Max:        1,
		LiveZone:   game.ZoneLibrary,
		ThenKey:    heistPicked,
		Carry:      forget,
	})
	return nil
}

// heistVictim is the opponent the item targets: the bullet's player target
// inside a ModeSteps bullet, otherwise the item's first legal one.
func heistVictim(ctx *Context) uuid.UUID {
	if occ := ctx.Occurrence(); occ >= 0 {
		if t, ok := ModeTarget(ctx, occ); ok && t.Kind == game.TargetPlayer {
			return t.ID
		}
		return uuid.Nil
	}
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			return t.ID
		}
	}
	return uuid.Nil
}

// heistLook makes heister a knower of the looked-at library cards, so the
// pick shows them, and returns the ones heister did not already know: the
// cards to forget again once the pick is made.
func heistLook(g *game.Game, heister, victim uuid.UUID, looked []uuid.UUID) []uuid.UUID {
	p := g.PlayerByIDForEffect(victim)
	if p == nil || p.Library == nil {
		return nil
	}
	want := make(map[uuid.UUID]bool, len(looked))
	for _, id := range looked {
		want[id] = true
	}
	var forget []uuid.UUID
	for i := range p.Library.Cards {
		c := &p.Library.Cards[i]
		if !want[c.InstanceID] {
			continue
		}
		if !c.IsKnownTo(heister) {
			forget = append(forget, c.InstanceID)
		}
		c.AddKnower(heister)
	}
	return forget
}

// heistPicked exiles the chosen card and forgets the rest; the carry is
// the cards the look made known. An on-disk key: never renamed, never
// reused.
var heistPicked = game.RegisterChooseCardsThen("choose-cards/heist-exile", func(g *game.Game, r game.CardsChosen) error {
	took := make(map[uuid.UUID]bool, len(r.Picked))
	for _, id := range r.Picked {
		took[id] = true
	}
	var unlearn []uuid.UUID
	for _, id := range r.Carry {
		if !took[id] {
			unlearn = append(unlearn, id)
		}
	}
	heistForget(g, r.Chooser, r.From, unlearn)
	for _, id := range r.Picked {
		if err := heistExile(g, r.Chooser, r.Source, id); err != nil {
			return err
		}
	}
	return nil
})

// heistForget drops heister's knowledge of the given cards that are still
// in victim's library: the two cards a heist looked at and left behind.
func heistForget(g *game.Game, heister, victim uuid.UUID, ids []uuid.UUID) {
	p := g.PlayerByIDForEffect(victim)
	if len(ids) == 0 || p == nil || p.Library == nil {
		return
	}
	drop := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		drop[id] = true
	}
	for i := range p.Library.Cards {
		c := &p.Library.Cards[i]
		if drop[c.InstanceID] && c.KnownBy != nil {
			delete(c.KnownBy, heister)
		}
	}
}

// heistExile exiles the heisted card face down with its cast permission.
// A card that has left the library since the look is not exiled.
func heistExile(g *game.Game, heister, source, id uuid.UUID) error {
	if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneLibrary {
		return nil
	}
	return g.ExileCardsFaceDownWithPermissionForEffect([]uuid.UUID{id}, heister, game.CastPermission{
		AnyColor:   true,
		AnyType:    true,
		Duration:   game.WhileInZoneDuration(),
		Source:     source,
		SourceName: heistSourceName(g, source),
		Label:      HeistPermissionLabel,
		CastOnly:   true,
	})
}

// heistSourceName is the heisting card's name, for the prompt and the
// permission row.
func heistSourceName(g *game.Game, source uuid.UUID) string {
	if c, ok := g.LookupCardForEffect(source); ok {
		return c.Name
	}
	return "Heist"
}

// HeistTwice is "heist target opponent's library twice": two heists, the
// second waiting for the first one's pick.
func HeistTwice() []Applier { return []Applier{Heist{}, Heist{}} }
