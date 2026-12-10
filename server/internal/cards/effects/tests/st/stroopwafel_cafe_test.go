package testsst

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardsst "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/st"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// stroopwafel_cafe_test.go — Stroopwafel Cafe (Unknown Event, S82 GAP12,
// #6479), on the real Planechase table, read as owner answer Q34 says.

var stroopwafelCafe = effectstest.PlaneFixture{Oracle: cardsst.StroopwafelCafeOracleID, Name: "Stroopwafel Cafe", TypeLine: "Plane — Amsterdam"}

const swcProdigalSorcerer = "5e961d15-5972-4e4b-9385-1cd7cd7c6bbe"

// swcTop puts `c` on top of p's library and returns its ID.
func swcTop(g *game.Game, p *game.Player, c game.Card) uuid.UUID {
	if c.InstanceID == uuid.Nil {
		c.InstanceID = uuid.New()
	}
	c.Owner, c.Controller = p.ID, p.ID
	g.WithWriteLock(func() { p.Library.PushTop(c) })
	g.RunStateChecksForTest()
	return c.InstanceID
}

func swcCard(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		t.Fatalf("card %s is gone", id)
	}
	return c
}

// swcFoodRow is the index of the top card's granted Food row, or -1.
func swcFoodRow(g *game.Game, id uuid.UUID) int {
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return -1
	}
	rows, _ := game.ActivatedAbilitiesWithOrigins(c)
	for i, r := range rows {
		if r.AnyTime && r.Cost.GraveyardSelf {
			return i
		}
	}
	return -1
}

func swcActivate(g *game.Game, p *game.Player, card uuid.UUID, index int) error {
	params, _ := json.Marshal(map[string]any{"source_card_id": card.String(), "ability_index": index, "strict": true})
	return actions.Dispatch(g, actions.Action{Type: actions.TypeActivateAbility, Player: p.ID, Caller: p.ID, Params: params})
}

func TestStroopwafelCafeIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(stroopwafelCafe.Oracle)
	if !ok {
		t.Fatal("Stroopwafel Cafe is not registered")
	}
	if spec.Name != stroopwafelCafe.Name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// "Players may look at the top card of their library at any time": each
// player sees their own top card, and nobody else's.
func TestStroopwafelCafeEachPlayerLooksAtTheirOwnTop(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, stroopwafelCafe)
	for _, p := range g.Seats {
		for _, q := range g.Seats {
			var sees bool
			g.WithWriteLock(func() { sees = g.LibraryTopVisibleToLocked(p.ID, q.ID) })
			if sees != (p.ID == q.ID) {
				t.Errorf("%s sees %s's top card: %v", q.Name, p.Name, sees)
			}
		}
	}
}

// The top card of each library is a Food artifact (CR 205.1a: its card
// types and their subtypes are replaced), and only the top card; drawing it
// makes it itself again and the next card the Food.
func TestStroopwafelCafeTopCardIsAFoodArtifact(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, stroopwafelCafe)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	second := swcTop(g, opp, game.Card{Name: "Second Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	top := swcTop(g, opp, game.Card{Name: "Top Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})

	c := swcCard(t, g, top)
	if !c.IsArtifact() || !c.HasSubtype("Food") || c.IsCreature() || c.HasSubtype("Bear") {
		t.Errorf("top card: artifact %v, Food %v, creature %v, Bear %v; want a Food artifact and nothing else",
			c.IsArtifact(), c.HasSubtype("Food"), c.IsCreature(), c.HasSubtype("Bear"))
	}
	if swcFoodRow(g, top) < 0 {
		t.Errorf("the top card has no Food ability")
	}
	if c := swcCard(t, g, second); c.IsArtifact() || !c.IsCreature() || swcFoodRow(g, second) >= 0 {
		t.Errorf("the second card is changed too: artifact %v, creature %v", c.IsArtifact(), c.IsCreature())
	}

	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneLibrary, Owner: opp.ID}, game.ZoneRef{Kind: game.ZoneHand, Owner: opp.ID}, top); err != nil {
		t.Fatalf("draw the top card: %v", err)
	}
	g.RunStateChecksForTest()
	if c := swcCard(t, g, top); c.IsArtifact() || !c.IsCreature() || swcFoodRow(g, top) >= 0 {
		t.Errorf("in the hand the card is still a Food: artifact %v, creature %v", c.IsArtifact(), c.IsCreature())
	}
	if c := swcCard(t, g, second); !c.IsArtifact() || !c.HasSubtype("Food") || swcFoodRow(g, second) < 0 {
		t.Errorf("the new top card is not a Food artifact with the ability")
	}

	// A shuffle moves no card across a zone and still changes the top.
	g.WithWriteLock(func() {
		cards := opp.Library.Cards
		cards[0], cards[len(cards)-1] = cards[len(cards)-1], cards[0]
	})
	g.RunStateChecksForTest()
	newTop := opp.Library.Cards[len(opp.Library.Cards)-1].InstanceID
	if c := swcCard(t, g, second); c.IsArtifact() || swcFoodRow(g, second) >= 0 {
		t.Errorf("after the reorder the old top card is still a Food")
	}
	if c := swcCard(t, g, newTop); !c.IsArtifact() || swcFoodRow(g, newTop) < 0 {
		t.Errorf("after the reorder the new top card is not a Food")
	}
}

// The Food ability, as Q34 reads it: its owner pays {2}, the top card goes
// to its owner's graveyard as the cost, and they gain 3 life. A player who
// does not hold priority may (Q34's mana-ability window); nobody else may
// activate another player's top card (CR 108.4).
func TestStroopwafelCafeFoodAbilityFromTheTop(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, stroopwafelCafe)
	holder := g.Seats[g.Turn.PriorityHolder]
	opp := g.Seats[(g.Turn.PriorityHolder+1)%len(g.Seats)]
	top := swcTop(g, opp, game.Card{Name: "Top Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	row := swcFoodRow(g, top)
	if row < 0 {
		t.Fatal("the top card has no Food ability")
	}

	effectstest.B06AddMana(holder, "C", "C")
	if err := swcActivate(g, holder, top, row); err == nil {
		t.Fatal("another player activated the opponent's top card")
	}
	if err := swcActivate(g, opp, top, row); err == nil {
		t.Fatal("activated with no mana")
	}
	if !opp.Library.Contains(top) {
		t.Fatal("a refused activation moved the card")
	}

	effectstest.B06AddMana(opp, "C", "C")
	life := opp.Life
	if err := swcActivate(g, opp, top, row); err != nil {
		t.Fatalf("activate the Food ability without priority: %v", err)
	}
	if !opp.Graveyard.Contains(top) {
		t.Fatal("the top card is not in its owner's graveyard after paying the cost")
	}
	if g.Seats[g.Turn.PriorityHolder].ID != opp.ID {
		t.Errorf("priority did not move to the activator (CR 117.3c)")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life+3 {
		t.Errorf("life %d -> %d, want +3", life, opp.Life)
	}
	if c := swcCard(t, g, top); c.IsArtifact() || !c.IsCreature() {
		t.Errorf("in the graveyard the card is still a Food artifact")
	}
	// The next card is now the Food, once each (the cost moved the last).
	if next := opp.Library.Cards[len(opp.Library.Cards)-1].InstanceID; swcFoodRow(g, next) < 0 {
		t.Errorf("the next top card has no Food ability")
	}
}

// "May play cards from the top of their library": every player, not only
// the planar controller, may cast the top card. It is cast as itself (CR
// 601.2a moves it to the stack, where it is no longer the top card).
func TestStroopwafelCafePlayFromTheTop(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, stroopwafelCafe)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	sorcerer := swcTop(g, me, game.Card{Name: "Prodigal Sorcerer", TypeLine: "Creature — Human Wizard", OracleID: swcProdigalSorcerer, ManaCost: "{2}{U}", Power: 1, Toughness: 1, Colors: []string{"U"}})
	effectstest.B06AddMana(me, "U", "C", "C")
	if err := g.CastSpell(me.ID, sorcerer, game.CastSpellParams{FromZone: string(game.ZoneLibrary), Strict: true}); err != nil {
		t.Fatalf("cast the top card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(sorcerer) {
		t.Fatal("the creature cast from the top is not on the battlefield")
	}
	if c := swcCard(t, g, sorcerer); !c.IsCreature() || c.IsArtifact() {
		t.Errorf("the permanent is a Food: creature %v, artifact %v", c.IsCreature(), c.IsArtifact())
	}

	// Not the second card.
	under := swcTop(g, me, game.Card{Name: "Prodigal Sorcerer", TypeLine: "Creature — Human Wizard", OracleID: swcProdigalSorcerer, ManaCost: "{2}{U}", Power: 1, Toughness: 1})
	swcTop(g, me, game.Card{Name: "Cover", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	effectstest.B06AddMana(me, "U", "C", "C")
	if err := g.CastSpell(me.ID, under, game.CastSpellParams{FromZone: string(game.ZoneLibrary), Strict: true}); err == nil {
		t.Error("cast the second card of the library")
	}
}

// A land on top is a Food artifact there, not a land (CR 205.1a), so it is
// not played as one, and it has no mana cost, which is unpayable (CR
// 202.1b, 118.6), so it is not cast either.
func TestStroopwafelCafeLandOnTopIsNeitherPlayedNorCast(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, stroopwafelCafe)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	land := swcTop(g, me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest", Layout: "normal"})
	if c := swcCard(t, g, land); c.IsLand() || !c.IsArtifact() {
		t.Fatalf("the top Forest: land %v, artifact %v; want a Food artifact", c.IsLand(), c.IsArtifact())
	}
	if err := g.CastSpell(me.ID, land, game.CastSpellParams{FromZone: string(game.ZoneLibrary), Strict: true}); !errors.Is(err, game.ErrNoManaCost) {
		t.Errorf("play the top Forest: err %v, want ErrNoManaCost", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) || !me.Library.Contains(land) {
		t.Errorf("the Forest left the library")
	}
}

// Off the plane every one of it stops.
func TestStroopwafelCafeEndsWhenPlaneswalkedAway(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, stroopwafelCafe)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	top := swcTop(g, opp, game.Card{Name: "Top Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	g.RunStateChecksForTest()
	if c := swcCard(t, g, top); c.IsArtifact() || swcFoodRow(g, top) >= 0 {
		t.Errorf("off the plane the top card is still a Food")
	}
	var sees bool
	g.WithWriteLock(func() { sees = g.LibraryTopVisibleToLocked(opp.ID, opp.ID) })
	if sees {
		t.Errorf("off the plane the owner still sees the top card")
	}
}

// Chaos: you may sacrifice a Food; if you do, draw a card, gain 3 life and
// each opponent loses 3 life. A Food the planar controller controls.
func TestStroopwafelCafeChaos(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, stroopwafelCafe)
	me := g.Seats[g.Turn.ActiveSeat]
	food := effectstest.PushToken(g, me.ID, effects.FoodToken())
	hand, life := me.Hand.Size(), me.Life
	opps := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		if p.ID != me.ID {
			opps[p.ID] = p.Life
		}
	}
	swcRollChaos(g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOwnPermanents(t, g, me.ID, food)
	if g.Battlefield.Contains(food) {
		t.Fatal("the Food was not sacrificed")
	}
	if me.Hand.Size() != hand+1 || me.Life != life+3 {
		t.Errorf("hand %d -> %d, life %d -> %d; want one card and 3 life", hand, me.Hand.Size(), life, me.Life)
	}
	for _, p := range g.Seats {
		if was, ok := opps[p.ID]; ok && p.Life != was-3 {
			t.Errorf("%s life %d -> %d, want -3", p.Name, was, p.Life)
		}
	}
}

// With no Food to sacrifice, nothing happens.
func TestStroopwafelCafeChaosWithoutAFood(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, stroopwafelCafe)
	me := g.Seats[g.Turn.ActiveSeat]
	hand, life := me.Hand.Size(), me.Life
	swcRollChaos(g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand || me.Life != life {
		t.Errorf("hand %d -> %d, life %d -> %d with no Food", hand, me.Hand.Size(), life, me.Life)
	}
	if p := effectstest.PendingOfKind(g, game.PendingChoiceChooseCards); p != nil {
		t.Errorf("a prompt is open with nothing to sacrifice: %+v", p)
	}
}

// swcRollChaos is a planar die roll by `roller` showing the chaos face (CR
// 901.9b).
func swcRollChaos(g *game.Game, roller uuid.UUID) {
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: roller, Sides: 6, PlanarFace: game.PlanarFaceChaos})
	})
	g.RunStateChecksForTest()
}

