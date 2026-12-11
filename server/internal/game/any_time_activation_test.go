package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// any_time_activation_test.go — the S82 GAP12 seam (#6479) at the engine:
// an AnyTime row needs no priority and hands its activator priority (CR
// 117.3c), a GraveyardSelf cost moves a library card to its owner's
// graveyard, LibraryTopOwnerEachPlayer, and a perpetual name in every zone.
// The card rows are in cards/effects (blank_test.go, stroopwafel_cafe_test.go).

// seedAnyTimeLibraryCard puts a card whose AnyTime row works from the
// library (or, with graveyard, pays GraveyardSelf) into p's library, at the
// bottom, or on top when top is set.
func seedAnyTimeLibraryCard(p *Player, top, graveyard bool, effect func(*Game, *StackItem) error) uuid.UUID {
	c := NewCard("Anywhere", p.ID)
	c.TypeLine = "Creature — Shapeshifter"
	cost := AbilityCost{Mana: "{0}"}
	if graveyard {
		cost.GraveyardSelf = true
	}
	c.ActivatedAbilities = []ActivatedAbilityShape{{
		Label:   "Anywhere, anytime",
		Cost:    cost,
		Zones:   []ZoneKind{ZoneLibrary, ZoneHand, ZoneBattlefield},
		AnyTime: true,
		Effect:  effect,
	}}
	if top {
		p.Library.PushTop(c)
	} else {
		p.Library.PushBottom(c)
	}
	return c.InstanceID
}

func TestAnAnyTimeRowNeedsNoPriorityAndHandsItToTheActivator(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	holder := g.Seats[g.Turn.PriorityHolder]
	other := g.Seats[(g.Turn.PriorityHolder+1)%len(g.Seats)]
	id := seedAnyTimeLibraryCard(other, false, false, noopEffect)
	if !g.AnyTimeRowForEffect(id, 0, "") {
		t.Fatal("the row is not reported AnyTime")
	}
	g.Turn.PassedInSuccession = g.Turn.PassedInSuccession.With(g.Turn.PriorityHolder)

	if err := g.ActivateAnyTime(other.ID, id, 0, ActivateAbilityParams{}); err != nil {
		t.Fatalf("ActivateAnyTime from the library: %v", err)
	}
	if item := onlyAbilityOnStack(g); item == nil || item.SourceCardID != id || item.Controller != other.ID {
		t.Fatalf("stack item = %+v, want the activator's ability", item)
	}
	if g.Seats[g.Turn.PriorityHolder].ID != other.ID {
		t.Errorf("priority with %s, want the activator (CR 117.3c)", g.Seats[g.Turn.PriorityHolder].Name)
	}
	if g.Turn.PassedInSuccession != 0 {
		t.Errorf("the passes made before the ability still count")
	}
	c := anyTimeCard(t, g, id)
	if !c.IsKnownTo(holder.ID) {
		t.Errorf("a card activated from a library is not revealed (CR 602.2a)")
	}
}

func TestAnAnyTimeRowIsTheOwnersAndSplitSecondStopsIt(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me, opp := g.Seats[0], g.Seats[1]
	id := seedAnyTimeLibraryCard(me, false, false, noopEffect)
	if err := g.ActivateAnyTime(opp.ID, id, 0, ActivateAbilityParams{}); !errors.Is(err, ErrCardCallerMismatch) {
		t.Errorf("an opponent activating my library card: %v, want ErrCardCallerMismatch (CR 108.4)", err)
	}
	g.SplitSecondActive = true
	if err := g.ActivateAnyTime(me.ID, id, 0, ActivateAbilityParams{}); !errors.Is(err, ErrSplitSecondActive) {
		t.Errorf("under split second: %v, want ErrSplitSecondActive (CR 702.61a)", err)
	}
}

func TestActivateAnyTimeRefusesAnOrdinaryRow(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me := g.Seats[0]
	src := seedBottomSelf(g, me.ID, me.ID, noopEffect)
	if g.AnyTimeRowForEffect(src, 0, "") {
		t.Fatal("an ordinary row is reported AnyTime")
	}
	if err := g.ActivateAnyTime(me.ID, src, 0, ActivateAbilityParams{}); !errors.Is(err, ErrNotAnyTime) {
		t.Errorf("ActivateAnyTime on an ordinary row: %v, want ErrNotAnyTime", err)
	}
	if !g.Battlefield.Contains(src) {
		t.Errorf("the refused activation paid its cost")
	}
}

// GraveyardSelf: the card goes from its library to its owner's graveyard as
// the cost, before the ability resolves, and it is no sacrifice.
func TestAGraveyardSelfCostPutsTheLibraryCardIntoTheGraveyard(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me := g.Seats[0]
	id := seedAnyTimeLibraryCard(me, true, true, noopEffect)
	sacs := countEventsOfKind(g, EventSacrifice)
	if err := g.ActivateAnyTime(me.ID, id, 0, ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if !me.Graveyard.Contains(id) || me.Library.Contains(id) {
		t.Fatalf("the card is not in its owner's graveyard after the cost")
	}
	if countEventsOfKind(g, EventSacrifice) != sacs {
		t.Errorf("putting a library card into the graveyard emitted a sacrifice")
	}
	if item := onlyAbilityOnStack(g); item == nil || item.SourceCardID != id {
		t.Fatalf("no ability on the stack from the moved card")
	}
}

// The component is paid from a library and nowhere else.
func TestAGraveyardSelfCostIsRefusedOutsideALibrary(t *testing.T) {
	if err := validateGraveyardSelfCostLocked(ZoneHand, AbilityCost{GraveyardSelf: true}); !errors.Is(err, ErrActivationZoneNotAllowed) {
		t.Errorf("from a hand: %v, want ErrActivationZoneNotAllowed", err)
	}
	if err := validateGraveyardSelfCostLocked(ZoneLibrary, AbilityCost{GraveyardSelf: true, ExileSelf: true}); !errors.Is(err, ErrInvalidParam) {
		t.Errorf("beside exile-this: %v, want ErrInvalidParam (CR 118.3)", err)
	}
	if err := validateGraveyardSelfCostLocked(ZoneLibrary, AbilityCost{GraveyardSelf: true}); err != nil {
		t.Errorf("from a library: %v", err)
	}
}

// A perpetual name is the card's in every zone (CR 612.8: only that name).
func TestAPerpetualNameHoldsInEveryZone(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	c := NewCard("Shapeshifter", me.ID)
	me.Hand.PushTop(c)
	g.WithWriteLock(func() {
		if err := g.PerpetuallyModifyForEffect(c.InstanceID, "test", SetNameMod("Lightning Bolt")); err != nil {
			t.Fatalf("PerpetuallyModifyForEffect: %v", err)
		}
	})
	check := func(where string) {
		t.Helper()
		got := anyTimeCard(t, g, c.InstanceID)
		if !CardNameMatches(*got, "Lightning Bolt") || CardNameMatches(*got, "Shapeshifter") {
			t.Errorf("%s: names %v, want only Lightning Bolt", where, NamesOf(*got))
		}
		if n := EffectiveNameOf(*got); n != "Lightning Bolt" {
			t.Errorf("%s: effective name %q", where, n)
		}
	}
	check("hand")
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneHand, Owner: me.ID}, ZoneRef{Kind: ZoneBattlefield}, c.InstanceID); err != nil {
		t.Fatalf("move: %v", err)
	}
	g.RunStateChecksForTest()
	check("battlefield")
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneLibrary, Owner: me.ID}, c.InstanceID); err != nil {
		t.Fatalf("move: %v", err)
	}
	check("library")
}

// "Players may look at the top card of their library": every owner, from a
// source any player controls.
func TestLibraryTopOwnerEachPlayerIsEachOwnersLook(t *testing.T) {
	prev := CatalogLibraryTopVisible
	CatalogLibraryTopVisible = func(key string) LibraryTopVisibility {
		if key == "test-each-look" {
			return LibraryTopOwnerEachPlayer
		}
		return LibraryTopHidden
	}
	t.Cleanup(func() { CatalogLibraryTopVisible = prev })
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := NewCard("Each Look", me.ID)
	src.OracleID = "test-each-look"
	g.Battlefield.PushTop(src)
	g.WithWriteLock(func() {
		if !g.LibraryTopVisibleToLocked(opp.ID, opp.ID) || !g.LibraryTopVisibleToLocked(me.ID, me.ID) {
			t.Errorf("an owner does not see their own top card")
		}
		if g.LibraryTopVisibleToLocked(opp.ID, me.ID) {
			t.Errorf("the source's controller sees an opponent's top card")
		}
	})
}

func anyTimeCard(t *testing.T, g *Game, id uuid.UUID) *Card {
	t.Helper()
	c, ok := g.LookupCardPtrForEffect(id)
	if !ok {
		t.Fatalf("card %s is gone", id)
	}
	return c
}
