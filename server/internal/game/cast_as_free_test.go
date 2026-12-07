package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// cast_as_free_test.go — S82 GAP9 seam S9-11 (#6479): a free cast during a
// resolution that may be made only as another card (cast_as_free.go).

func castAsFreeExileCard(g *Game, p *Player, name, typeLine, cost string) uuid.UUID {
	c := NewCard(name, p.ID)
	c.OracleID = "oracle-" + name
	c.TypeLine = typeLine
	c.ManaCost = cost
	g.Exile.PushTop(c)
	return c.InstanceID
}

func castAsFreeNamePrompt(g *Game, p *Player) *PendingChoice {
	var open *PendingChoice
	g.WithWriteLock(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == PendingChoiceCardName && c.Chooser == p.ID {
				open = c
			}
		}
	})
	return open
}

func castAsFreeResolutionCast(g *Game, p *Player) *PendingChoice {
	var open *PendingChoice
	g.WithWriteLock(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == PendingChoiceResolutionCast && c.Chooser == p.ID {
				open = c
			}
		}
	})
	return open
}

func TestCastAsFreeAsksTheCardThenOffersItsFreeCastAsThatCard(t *testing.T) {
	g, me := castAsTable(t)
	src := castAsSource(g, me.ID, castAsChosenSource)
	elf := castAsFreeExileCard(g, me, "Some Elf", "Creature — Elf", "{1}{G}")
	g.WithWriteLock(func() {
		g.resolutionOpen = true
		g.OfferCastAsAnotherCardFreeForEffect(me.ID, src, 0, elf, "Test Plane")
	})
	open := castAsFreeNamePrompt(g, me)
	if open == nil {
		t.Fatal("no card-name prompt")
	}
	if !slices.Equal(open.NameVocabulary, []string{"Grizzly Bears", "Runeclaw Bear"}) {
		t.Errorf("vocabulary %v", open.NameVocabulary)
	}
	if err := g.ResolveCardNameChoice(open.ID, me.ID, "Grizzly Bears"); err != nil {
		t.Fatal(err)
	}
	c, zone := castAsFind(g, elf)
	if zone != ZoneExile || c.Name != "Grizzly Bears" || c.CastAs == nil || !c.CastAs.Declared {
		t.Fatalf("after the name the card is %q in %s (cast-as %+v), want it declared as Grizzly Bears in exile", c.Name, zone, c.CastAs)
	}
	offer := castAsFreeResolutionCast(g, me)
	if offer == nil || !slices.Contains(offer.DiscardOptions, elf) || offer.MayCastKeyword != MayCastKeywordFreeCast {
		t.Fatalf("no free resolution cast of the card: %+v", offer)
	}
	if err := g.CastSpell(me.ID, elf, CastSpellParams{Strict: true, FromZone: string(ZoneExile)}); err != nil {
		t.Fatalf("free cast: %v", err)
	}
	if c, zone := castAsFind(g, elf); zone != ZoneStack || c.Name != "Grizzly Bears" {
		t.Fatalf("cast as %q in %s, want Grizzly Bears on the stack", c.Name, zone)
	}
}

func TestCastAsFreeDeclinedIsItsOwnCardAgain(t *testing.T) {
	g, me := castAsTable(t)
	src := castAsSource(g, me.ID, castAsChosenSource)
	elf := castAsFreeExileCard(g, me, "Some Elf", "Creature — Elf", "{1}{G}")
	g.WithWriteLock(func() {
		g.resolutionOpen = true
		g.OfferCastAsAnotherCardFreeForEffect(me.ID, src, 0, elf, "Test Plane")
	})
	if err := g.ResolveCardNameChoice(castAsFreeNamePrompt(g, me).ID, me.ID, "Runeclaw Bear"); err != nil {
		t.Fatal(err)
	}
	offer := castAsFreeResolutionCast(g, me)
	if offer == nil {
		t.Fatal("no resolution cast")
	}
	if err := g.ResolvePendingChoice(offer.ID, me.ID, nil); err != nil {
		t.Fatal(err)
	}
	c, zone := castAsFind(g, elf)
	if zone != ZoneExile || c.Name != "Some Elf" || c.CastAs != nil {
		t.Fatalf("declined card is %q in %s (cast-as %+v), want its own card in exile", c.Name, zone, c.CastAs)
	}
}

func TestCastAsFreeOutsideAResolutionOffersNoCastAndUndoesTheStamp(t *testing.T) {
	g, me := castAsTable(t)
	src := castAsSource(g, me.ID, castAsChosenSource)
	elf := castAsFreeExileCard(g, me, "Some Elf", "Creature — Elf", "{1}{G}")
	g.WithWriteLock(func() { g.OfferCastAsAnotherCardFreeForEffect(me.ID, src, 0, elf, "Test Plane") })
	if err := g.ResolveCardNameChoice(castAsFreeNamePrompt(g, me).ID, me.ID, "Grizzly Bears"); err != nil {
		t.Fatal(err)
	}
	if castAsFreeResolutionCast(g, me) != nil {
		t.Error("a resolution cast was offered with no resolution open")
	}
	if c, _ := castAsFind(g, elf); c.Name != "Some Elf" || c.CastAs != nil {
		t.Errorf("the card is %q (cast-as %+v), want its own card", c.Name, c.CastAs)
	}
}

func TestCastAsFreeAsksNothingWithoutThePermissionOrAMatch(t *testing.T) {
	g, me := castAsTable(t)
	src := castAsSource(g, me.ID, castAsChosenSource)
	named := castAsSource(g, me.ID, castAsNamedSource) // FromHand: never exile
	elf := castAsFreeExileCard(g, me, "Some Elf", "Creature — Elf", "{1}{G}")
	odd := castAsFreeExileCard(g, me, "Odd Thing", "Artifact", "{9}")
	g.WithWriteLock(func() {
		g.resolutionOpen = true
		g.OfferCastAsAnotherCardFreeForEffect(me.ID, src, 1, elf, "no such slot")
		g.OfferCastAsAnotherCardFreeForEffect(me.ID, uuid.New(), 0, elf, "no such source")
		g.OfferCastAsAnotherCardFreeForEffect(me.ID, named, 0, elf, "a hand-only permission")
		g.OfferCastAsAnotherCardFreeForEffect(me.ID, src, 0, odd, "no catalog card matches")
		g.OfferCastAsAnotherCardFreeForEffect(g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, src, 0, elf, "another player's permission and card")
	})
	if n := len(g.PendingChoices); n != 0 {
		t.Errorf("%d prompts asked, want none", n)
	}
}
