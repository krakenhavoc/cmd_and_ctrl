package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// frogkin_kidnapper_test.go — S9-12: "When Frogkin Kidnapper enters,
// target opponent reveals their hand. Choose a nonland card from it.
// Ransom that card. (Exile it. Its owner may pay {3} at any time to return
// it to their hand.)"

const frogkinKidnapperOracle = "ad2e7625-8651-43e6-86b4-d49ea1eb0244"

// frogkinRansoms casts the Kidnapper, targets the opponent and resolves
// the trigger; the opponent's hand holds one nonland card and one land,
// so the pick is forced.
func frogkinRansoms(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	opp.Hand.Cards = nil
	spell := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: spell, Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", Owner: opp.ID, Controller: opp.ID})
	land := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: land, Name: "Island", TypeLine: "Basic Land — Island", Owner: opp.ID, Controller: opp.ID})
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{C}{B}")
	if _, err := effectstest.AvB13Cast(t, g, game.Card{Name: "Frogkin Kidnapper", TypeLine: "Creature — Frog Rogue", ManaCost: "{1}{B}",
		Power: 2, Toughness: 1, OracleID: frogkinKidnapperOracle}, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g) // the creature
	effectstest.AnswerPickTargetPlayerIfOpen(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g) // the entry trigger
	// "Choose a nonland card from it": the Kidnapper's controller picks.
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceRevealedHandPick {
			if err := g.ResolvePendingChoice(c.ID, c.Chooser, []uuid.UUID{spell}); err != nil {
				t.Fatalf("revealed-hand pick: %v", err)
			}
			break
		}
	}
	return g, me, opp, spell, land
}

func TestFrogkinKidnapperRansomsTheChosenCard(t *testing.T) {
	g, _, opp, spell, land := frogkinRansoms(t)
	if !g.Exile.Contains(spell) {
		t.Fatal("the nonland card should be exiled")
	}
	if !opp.Hand.Contains(land) {
		t.Error("the land stays in the hand")
	}
	var offers []game.RansomOffer
	g.ReadSnapshot(func() { offers = g.RansomOffersLocked(opp.ID) })
	if len(offers) != 1 || offers[0].CardID != spell || offers[0].Cost != "{3}" {
		t.Fatalf("ransom offers = %+v, want the exiled card at {3}", offers)
	}
}

func TestTheOwnerPaysTheRansomToReturnTheCard(t *testing.T) {
	g, me, opp, spell, _ := frogkinRansoms(t)
	// Not the owner: the Kidnapper's controller cannot pay it.
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.PerformSpecialAction(me.ID, spell, game.SpecialActionRansom, game.SpecialActionParams{Strict: true}); err == nil {
		t.Fatal("a player who does not own the card paid its ransom")
	}
	// The owner, on the Kidnapper's controller's turn (priority is the
	// dispatcher's check).
	effectstest.FloatMana(t, g, opp, "{C}{C}")
	if err := g.PerformSpecialAction(opp.ID, spell, game.SpecialActionRansom, game.SpecialActionParams{Strict: true}); err == nil {
		t.Fatal("a ransom of {3} was paid with two mana")
	}
	effectstest.FloatMana(t, g, opp, "{C}")
	if err := g.PerformSpecialAction(opp.ID, spell, game.SpecialActionRansom, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("paying the ransom: %v", err)
	}
	if !opp.Hand.Contains(spell) || g.Exile.Contains(spell) {
		t.Fatal("the ransomed card should be back in its owner's hand")
	}
	var offers []game.RansomOffer
	g.ReadSnapshot(func() { offers = g.RansomOffersLocked(opp.ID) })
	if len(offers) != 0 {
		t.Errorf("a paid ransom is still offered: %+v", offers)
	}
}

func TestARansomSurvivesASnapshotRestore(t *testing.T) {
	g, _, opp, spell, _ := frogkinRansoms(t)
	r := effectstest.RestoreThroughJSON(t, g)
	var offers []game.RansomOffer
	r.ReadSnapshot(func() { offers = r.RansomOffersLocked(opp.ID) })
	if len(offers) != 1 || offers[0].CardID != spell || offers[0].Cost != "{3}" {
		t.Fatalf("after a restore the ransom offers = %+v, want the exiled card at {3}", offers)
	}
}
