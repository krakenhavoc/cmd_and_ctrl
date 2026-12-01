package testscm

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Conspiracy cards that exile drafted cards before the game, and Aether
// Searcher (#6102).

const (
	cdArcaneSavantOracle    = "6b8c69ac-1856-4070-9489-798a6b224268"
	cdCallerOracle          = "da81d8ad-b2f8-4d7c-bc41-749c95c967b5"
	cdVolatileChimeraOracle = "f343e5c8-7c43-4c97-b922-2002c7ab51ab"
	cdAetherSearcherOracle  = "80ea63fd-691a-45ba-a4bf-862e5ec2922d"
	cdDivinationOracle      = "273b339c-964b-4a18-8eb5-ceb8abcdfd9e"
	cdGrizzlyBearsOracle    = "14c8f55d-d177-4c25-a931-ebeb9e6062a0"
	cdSerraAngelOracle      = "4b7ac066-e5c7-43e6-9e7e-2739b24a905d"
)

func TestConspiracyDraftCastCardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		cdArcaneSavantOracle: "Arcane Savant", cdCallerOracle: "Caller of the Untamed",
		cdVolatileChimeraOracle: "Volatile Chimera", cdAetherSearcherOracle: "Aether Searcher",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %q %v", name, spec.Name, ok)
		}
	}
}

// draftedTable seats two players, player 0's deck holding `deck` and its
// sideboard `side` (the rest of a drafted pool), with a draft record when
// drafted is true, and starts.
func draftedTable(t *testing.T, drafted bool, deck []game.Card, side []game.Card) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := range 2 {
		cards := make([]game.Card, 20)
		for j := range cards {
			cards[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if i == 0 {
			cards = append(cards, deck...)
			for _, s := range side {
				s.IsSideboard = true
				cards = append(cards, s)
			}
		}
		p, err := g.AddPlayer(string(rune('A'+i)), cards)
		if err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
		if drafted {
			if err := g.SetDraftRecord(p.ID, &game.DraftRecord{Seat: i}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g
}

func card(name, typeLine, oracle string) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle}
}

func keepAll(t *testing.T, g *game.Game) {
	t.Helper()
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
}

// "Before you shuffle your deck to start the game, you may reveal this
// card from your deck and exile an instant or sorcery card you drafted
// that isn't in your deck." The deal waits for the answer; only an
// instant or sorcery of the sideboard is offered; the card is exiled.
func TestArcaneSavantExilesADraftedSorceryBeforeTheDeal(t *testing.T) {
	div := card("Divination", "Sorcery", cdDivinationOracle)
	bears := card("Grizzly Bears", "Creature — Bear", cdGrizzlyBearsOracle)
	g := draftedTable(t, true, []game.Card{card("Arcane Savant", "Creature — Human Wizard", cdArcaneSavantOracle)}, []game.Card{div, bears})
	me := g.Seats[0]
	if g.PendingDealSeat == nil {
		t.Fatal("the deal did not wait for the Savant's question")
	}
	if err := g.KeepHand(me.ID); err == nil {
		t.Fatal("a hand was kept before the deal")
	}
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil || len(pick.ChooseCards) != 1 || pick.ChooseCards[0] != div.InstanceID {
		t.Fatalf("offered %+v, want only Divination", pick)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, div.InstanceID)
	if g.PendingDealSeat != nil || me.Hand.Size() != 7 {
		t.Fatalf("the deal did not go on: pending %v, hand %d", g.PendingDealSeat, me.Hand.Size())
	}
	if !g.Exile.Contains(div.InstanceID) {
		t.Fatal("Divination is not in exile")
	}
	var got []uuid.UUID
	g.ReadSnapshot(func() { got = g.DraftExiledWith(me.ID, "Arcane Savant") })
	if len(got) != 1 || got[0] != div.InstanceID {
		t.Fatalf("exiled with Arcane Savant: %v", got)
	}
	keepAll(t, g)
	// The Savant enters: copy Divination and cast the copy for free.
	effectstest.AdvanceToMain(t, g)
	before := me.Hand.Size()
	effectstest.CastHoldCreature(t, g, "Arcane Savant", "Creature — Human Wizard", cdArcaneSavantOracle, 3, 3)
	offer := effectstest.ResolutionCastOfferFor(g, me.ID)
	if offer == nil {
		t.Fatal("no free cast of the copy is offered")
	}
	copyID := offer.DiscardOptions[0]
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, copyID, game.CastSpellParams{}); err != nil {
		t.Fatalf("casting the copy: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - before; got != 2 {
		t.Fatalf("the copy drew %d, want 2", got)
	}
	if !g.Exile.Contains(div.InstanceID) {
		t.Fatal("the original left exile")
	}
}

// A player whose deck was not drafted is not asked: the deal goes on.
func TestArcaneSavantOutsideADraftAsksNothing(t *testing.T) {
	div := card("Divination", "Sorcery", cdDivinationOracle)
	g := draftedTable(t, false, []game.Card{card("Arcane Savant", "Creature — Human Wizard", cdArcaneSavantOracle)}, []game.Card{div})
	if g.PendingDealSeat != nil || effectstest.ChooseCardsChoiceFor(g, g.Seats[0].ID) != nil {
		t.Fatal("an undrafted deck was asked")
	}
}

// Volatile Chimera: none, or three or more.
func TestVolatileChimeraExilesNoneOrThreeOrMore(t *testing.T) {
	var side []game.Card
	for range 4 {
		b := card("Grizzly Bears", "Creature — Bear", cdGrizzlyBearsOracle)
		b.Power, b.Toughness, b.ManaCost = 2, 2, "{1}{G}"
		side = append(side, b)
	}
	g := draftedTable(t, true, []game.Card{card("Volatile Chimera", "Creature — Elemental Chimera", cdVolatileChimeraOracle)}, side)
	me := g.Seats[0]
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no question")
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{side[0].InstanceID, side[1].InstanceID}); err == nil {
		t.Fatal("two cards were accepted")
	}
	effectstest.AnswerChooseCards(t, g, me.ID, side[0].InstanceID, side[1].InstanceID, side[2].InstanceID)
	var got []uuid.UUID
	g.ReadSnapshot(func() { got = g.DraftExiledWith(me.ID, "Volatile Chimera") })
	if len(got) != 3 {
		t.Fatalf("%d exiled, want 3", len(got))
	}
	keepAll(t, g)
	effectstest.AdvanceToMain(t, g)
	chimera := effectstest.B12Push(g, me.ID, "Volatile Chimera", "Creature — Elemental Chimera", cdVolatileChimeraOracle, 3, 2)
	effectstest.RavB2MustActivate(t, g, me.ID, chimera, 0, game.ActivateAbilityParams{}, "R", "R")
	if p, tt := effectstest.PtOf(t, g, chimera); p != 2 || tt != 2 {
		t.Fatalf("the Chimera is %d/%d, want a 2/2 Grizzly Bears", p, tt)
	}
	// It keeps the ability, so it can do it again.
	effectstest.RavB2MustActivate(t, g, me.ID, chimera, 0, game.ActivateAbilityParams{}, "R", "R")
}

// Caller of the Untamed: X is the exiled card's mana value.
func TestCallerOfTheUntamedCopiesTheExiledCreature(t *testing.T) {
	angel := card("Serra Angel", "Creature — Angel", cdSerraAngelOracle)
	angel.ManaCost = "{3}{W}{W}"
	angel.Power, angel.Toughness = 4, 4
	g := draftedTable(t, true, []game.Card{card("Caller of the Untamed", "Creature — Elf Shaman", cdCallerOracle)}, []game.Card{angel})
	me := g.Seats[0]
	effectstest.AnswerChooseCards(t, g, me.ID, angel.InstanceID)
	keepAll(t, g)
	effectstest.AdvanceToMain(t, g)
	caller := effectstest.B12Push(g, me.ID, "Caller of the Untamed", "Creature — Elf Shaman", cdCallerOracle, 2, 4)
	before := g.Battlefield.Size()
	// X = 4 makes nothing; X = 5 makes the Angel.
	effectstest.RavB2MustActivate(t, g, me.ID, caller, 0, game.ActivateAbilityParams{XValue: 4}, "G", "G", "G", "G")
	if g.Battlefield.Size() != before {
		t.Fatal("X = 4 made a token")
	}
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == caller {
				g.Battlefield.Cards[i].Tapped = false
			}
		}
	})
	effectstest.RavB2MustActivate(t, g, me.ID, caller, 0, game.ActivateAbilityParams{XValue: 5}, "G", "G", "G", "G", "G")
	if effectstest.FindBattlefieldByName(g, "Serra Angel") == uuid.Nil {
		t.Fatal("no Serra Angel token")
	}
}

// Aether Searcher: a hand card with a noted name is cast free.
func TestAetherSearcherCastsANotedCardFromHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g.SetDraftRecordForTest(me.ID, &game.DraftRecord{Notes: []game.DraftNote{{Card: "Aether Searcher", Kind: game.DraftNoteName, Name: "Divination"}}})
	div := card("Divination", "Sorcery", cdDivinationOracle)
	div.Owner, div.Controller = me.ID, me.ID
	me.Hand.PushTop(div)
	effectstest.CastHoldCreature(t, g, "Aether Searcher", "Artifact Creature — Construct", cdAetherSearcherOracle, 6, 4)
	effectstest.AnswerMayChoice(t, g, me.ID, false)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil || len(pick.ChooseCards) != 1 || pick.ChooseCards[0] != div.InstanceID {
		t.Fatalf("offered %+v, want the Divination in hand", pick)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, div.InstanceID)
	before := me.Hand.Size()
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, div.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("casting Divination free: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// Divination left the hand (-1) and drew two (+2).
	if got := me.Hand.Size() - before; got != 1 {
		t.Fatalf("hand changed by %d after the free Divination, want +1", got)
	}
	if me.Graveyard.Contains(div.InstanceID) == false {
		t.Fatal("Divination is not in the graveyard")
	}
}

// Outside a draft nothing was noted: nothing is offered.
func TestAetherSearcherOutsideADraftFindsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	div := card("Divination", "Sorcery", cdDivinationOracle)
	div.Owner, div.Controller = me.ID, me.ID
	me.Hand.PushTop(div)
	effectstest.CastHoldCreature(t, g, "Aether Searcher", "Artifact Creature — Construct", cdAetherSearcherOracle, 6, 4)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	if effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
		t.Fatal("a card was offered with nothing noted")
	}
}
