package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exiled_with_link_test.go — #7670: the cards that read "exiled with this"
// back off the event log also link the exiled card to their permanent, so
// the view can name it. One card per exile verb.

const (
	linkMox      = "ec3d4466-547c-4e02-b1b5-a156ec4637e9"
	linkValakut  = "d6861319-ae16-4e6c-af87-a264f667d694"
	linkDots     = "a29e2c70-8909-465b-9cec-1a7037250313"
	linkRazer    = "90646d77-9b35-4f87-94ee-255c9f150456"
	linkHorizons = "ca945c1e-efa3-4bb2-bf5a-379b93409855"
	linkSearch   = "fe1b0b19-0994-4bc7-ab6c-d1419d274f40"
	linkORing    = "bd9b9772-f5f9-4c6b-913e-7193bea5d0a7"
)

// viewLink is exiled_with on an exiled card, on `viewer`'s own frame.
func viewLink(t *testing.T, g *game.Game, viewer, card uuid.UUID) string {
	t.Helper()
	for _, c := range protocol.FilterViewFor(protocol.ViewOfGame(g), viewer.String()).Exile.Cards {
		if c.InstanceID == card.String() {
			return c.ExiledWith
		}
	}
	t.Fatalf("card %s is not in the exile view", card)
	return ""
}

func wantLinkForAll(t *testing.T, g *game.Game, card uuid.UUID, want string) {
	t.Helper()
	for _, s := range g.Seats {
		if got := viewLink(t, g, s.ID, card); got != want {
			t.Errorf("%s sees exiled_with %q, want %q", s.Name, got, want)
		}
	}
}

// forgetLinks makes every exiled card what a table saved before the link
// was stamped has.
func forgetLinks(g *game.Game) {
	g.WithWriteLock(func() {
		for i := range g.Exile.Cards {
			g.Exile.Cards[i].ExiledWith = game.PermissionCardRef{}
			g.Exile.Cards[i].ExiledWithAbility = game.AbilityRef{}
			g.Exile.Cards[i].ExiledWithTurn = 0
		}
	})
}

// valakutWithACard is a Valakut Exploration that has exiled one card.
func valakutWithACard(t *testing.T) (*game.Game, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	valakut := effectstest.SeedPermanentWithOracle(g, me.ID, "Valakut Exploration", "Enchantment", linkValakut)
	loot := effectstest.StackLibrary(me, "Stashed Bolt", "Instant", "{R}")
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	effectstest.PassPriorityAroundTable(t, g)
	return g, valakut, loot
}

func TestExiledWithLinkNamesThePermanentToEverySeat(t *testing.T) {
	g, valakut, loot := valakutWithACard(t)
	wantLinkForAll(t, g, loot, valakut.String())
}

// CR 400.7: a Valakut that left and came back is a new object. The view stops
// naming it, and it sweeps nothing.
func TestExiledWithLinkIsLostWhenTheSourceReturns(t *testing.T) {
	g, valakut, loot := valakutWithACard(t)
	effectstest.DdFlicker(t, g, valakut)
	wantLinkForAll(t, g, loot, "")
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(loot) {
		t.Error("the returned Valakut swept a card its earlier object exiled")
	}
}

// A table saved before the link has the event log and no stamp: the card
// still counts as exiled with the enchantment.
func TestExiledCardWithNoLinkStillCountsForItsPermanent(t *testing.T) {
	g, _, loot := valakutWithACard(t)
	forgetLinks(g)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Seats[0].Graveyard.Contains(loot) {
		t.Error("a card exiled before the link was stamped was not swept")
	}
}

// CR 406.3a: nobody may look at Connecting the Dots' cards, so no seat's view
// says what one is exiled with, though the card carries the link.
func TestExiledWithLinkOfAFaceDownCardIsHiddenFromEverySeat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	dots := effectstest.B12Push(g, me.ID, "Connecting the Dots", "Enchantment", linkDots, 0, 0)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	top := effectstest.SeedLibrary(me, "Top")
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.FindCardAnywhere(t, g, top[0])
	if !c.FaceDown || c.ExiledWith.ID != dots {
		t.Fatalf("face down %v, exiled with %s; want true and %s", c.FaceDown, c.ExiledWith.ID, dots)
	}
	for _, s := range g.Seats {
		if c.IsKnownTo(s.ID) {
			t.Errorf("%s may look at the face-down card", s.Name)
		}
	}
	wantLinkForAll(t, g, top[0], "")
}

// The imprint pick lands after the trigger has resolved, so the link comes
// off the asking item the prompt carries. A prompt saved without one still
// exiles the card, and the Mox still taps for its colour.
func TestChromeMoxLinksItsImprint(t *testing.T) {
	for name, asked := range map[string]bool{"asked": true, "a prompt saved before the link": false} {
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			bolt := effectstest.PushChromeMoxHandCard(me, "A Red Instant", "Instant", []string{"R"})
			mox := effectstest.CastCatalogSpell(t, g, "Chrome Mox", "Artifact", linkMox, nil)
			effectstest.PassPriorityAroundTable(t, g)
			pick := effectstest.LatestChooseCardsFor(g, me.ID)
			if pick == nil {
				t.Fatal("no imprint prompt")
			}
			want := mox.String()
			if !asked {
				g.WithWriteLock(func() { pick.Asked = nil })
				want = ""
			}
			if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{bolt}); err != nil {
				t.Fatal(err)
			}
			wantLinkForAll(t, g, bolt, want)
			if err := g.ActivateManaAbility(me.ID, mox, 0, game.ManaAbilityParams{}); err != nil {
				t.Fatal(err)
			}
			if u := me.ManaPool.Units(); len(u) != 1 || u[0].Color != "R" {
				t.Errorf("pool = %+v, want one {R}", u)
			}
		})
	}
}

func TestExiledWithLinkAcrossTheExileVerbs(t *testing.T) {
	t.Run("two targets at once: Unlicensed Hearse", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		hearse := effectstest.PushCatalogPermanent(g, me.ID, "Unlicensed Hearse", "Artifact — Vehicle", effectstest.OracleUnlicensedHearse, false)
		a := effectstest.Batch01GraveyardCard(opp, "A", "Sorcery")
		b := effectstest.Batch01GraveyardCard(opp, "B", "Sorcery")
		effectstest.AdvanceToMain(t, g)
		if err := g.ActivateCatalogAbility(me.ID, hearse, 0, game.ActivateAbilityParams{Targets: effectstest.SgCards(a, b)}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		wantLinkForAll(t, g, a, hearse.String())
		wantLinkForAll(t, g, b, hearse.String())
	})
	t.Run("a sweep: Realm Razer", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		land := effectstest.B12Permanent(g, opp.ID, "Their Island", "Basic Land — Island")
		razer := effectstest.CastCatalogSpell(t, g, "Realm Razer", "Creature — Beast", linkRazer, nil)
		effectstest.PassPriorityAroundTable(t, g)
		wantLinkForAll(t, g, land, razer.String())
	})
	t.Run("a search: Endless Horizons", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		plains := effectstest.StackLibrary(me, "Plains", "Basic Land — Plains", "")
		horizons := effectstest.CastCatalogSpell(t, g, "Endless Horizons", "Enchantment", linkHorizons, nil)
		effectstest.PassPriorityAroundTable(t, g)
		pc := effectstest.ChkB1OpenSearch(g)
		if pc == nil {
			t.Fatal("no search prompt")
		}
		if err := g.ResolveSearchLibrary(pc.ID, pc.Chooser, []uuid.UUID{plains}); err != nil {
			t.Fatal(err)
		}
		wantLinkForAll(t, g, plains, horizons.String())
	})
	t.Run("the top five cards: Search the City", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		top := effectstest.SeedLibrary(me, "A", "B", "C", "D", "E", "F")
		city := effectstest.CastCatalogSpell(t, g, "Search the City", "Enchantment", linkSearch, nil)
		effectstest.PassPriorityAroundTable(t, g)
		for _, id := range top[:5] {
			wantLinkForAll(t, g, id, city.String())
		}
		if g.Exile.Contains(top[5]) {
			t.Error("a sixth card was exiled")
		}
	})
	t.Run("until this leaves: Oblivion Ring", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
		bear := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
		ring := effectstest.CastCatalogSpell(t, g, "Oblivion Ring", "Enchantment", linkORing, nil)
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.LatestPickTarget(g, me.ID) != nil {
			effectstest.PickCard(t, g, me.ID, bear)
			effectstest.PassPriorityAroundTable(t, g)
		}
		wantLinkForAll(t, g, bear, ring.String())
	})
}
