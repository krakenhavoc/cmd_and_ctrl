package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// token_treatment_test.go — S82 GAP12 (#6479): "You may treat Food tokens
// as though they were Junk tokens and vice versa" (token_treatment.go).

const tokenTreatmentKey = "test-gap12-bin-chicken"

// tokenTreatmentGame is a two-seat game where seat 0 controls a permanent
// with the Food/Junk treatment, and each seat controls one Junk token and
// one Food token. It returns the game, the permanent and the four tokens
// (my Junk, my Food, their Junk, their Food).
func tokenTreatmentGame(t *testing.T) (g *Game, bin, myJunk, myFood, oppJunk, oppFood uuid.UUID) {
	t.Helper()
	withCatalogDefs(t, map[string]*CardDef{
		tokenTreatmentKey: {TokenTreatments: []TokenTreatment{{A: "Food", B: "Junk"}}},
	})
	RegisterTokenTreatment(TokenTreatment{A: "Food", B: "Junk"})
	g = newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bin = pushBattlefieldForTest(g, me.ID, "Bin Chicken", "Creature — Bird Pest", tokenTreatmentKey)
	myJunk = pushBattlefieldForTest(g, me.ID, "Junk", "Token Artifact — Junk", "")
	myFood = pushBattlefieldForTest(g, me.ID, "Food", "Token Artifact — Food", "")
	oppJunk = pushBattlefieldForTest(g, opp.ID, "Junk", "Token Artifact — Junk", "")
	oppFood = pushBattlefieldForTest(g, opp.ID, "Food", "Token Artifact — Food", "")
	return g, bin, myJunk, myFood, oppJunk, oppFood
}

func ttCard(t *testing.T, g *Game, id uuid.UUID) Card {
	t.Helper()
	c := findBattlefieldCard(g, id)
	if c == nil {
		t.Fatalf("card %s is not on the battlefield", id)
	}
	return *c
}

// The treatment is its controller's: a Junk token (theirs or anyone's) is a
// Food to them and a Food token a Junk, and to nobody else; the object's own
// subtypes do not change, and a nontoken Junk artifact is not treated.
func TestTokenTreatmentIsReadForItsControllerAlone(t *testing.T) {
	g, _, myJunk, myFood, oppJunk, oppFood := tokenTreatmentGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	plain := pushBattlefieldForTest(g, me, "Junk Sculpture", "Artifact — Junk", "")
	cases := []struct {
		name  string
		asker uuid.UUID
		card  uuid.UUID
		sub   string
		want  bool
	}{
		{"my Junk token is a Food to me", me, myJunk, "Food", true},
		{"my Food token is a Junk to me", me, myFood, "Junk", true},
		{"their Junk token is a Food to me", me, oppJunk, "Food", true},
		{"their Food token is a Junk to me", me, oppFood, "Junk", true},
		{"my Junk token is no Food to them", opp, myJunk, "Food", false},
		{"their Junk token is no Food to them", opp, oppJunk, "Food", false},
		{"a nontoken Junk artifact is not treated", me, plain, "Food", false},
		{"a Junk token is no Treasure", me, myJunk, "Treasure", false},
		{"a Food token stays a Food", opp, myFood, "Food", true},
		{"nobody asking reads the object alone", uuid.Nil, myJunk, "Food", false},
	}
	for _, tc := range cases {
		if got := g.SubtypeForEffect(tc.asker, ttCard(t, g, tc.card), tc.sub); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
	if ttCard(t, g, myJunk).HasSubtype("Food") {
		t.Error("the Junk token itself became a Food")
	}
}

// The "may" is a standing choice: a free row on the permanent, offered to its
// controller only, switches it off and on; a snapshot carries it; the
// treatment ends when the permanent leaves.
func TestTokenTreatmentSwitchesOffAndOnAndSurvivesARestore(t *testing.T) {
	g, bin, myJunk, _, _, _ := tokenTreatmentGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	offers := g.SpecialActionsOfferedLocked(me.ID, ttCard(t, g, bin), ZoneBattlefield)
	if len(offers) != 1 || offers[0].Kind != SpecialActionTreatTokens || offers[0].Label != "Stop treating Food and Junk tokens as each other" {
		t.Fatalf("offers %+v, want the one stop row", offers)
	}
	if got := g.SpecialActionsOfferedLocked(opp.ID, ttCard(t, g, bin), ZoneBattlefield); len(got) != 0 {
		t.Errorf("the opponent is offered %+v", got)
	}
	if err := g.PerformSpecialAction(opp.ID, bin, SpecialActionTreatTokens, SpecialActionParams{}); !errors.Is(err, ErrCardNotFound) {
		t.Errorf("opponent's switch: %v, want card not found", err)
	}
	if err := g.PerformSpecialAction(me.ID, bin, SpecialActionTreatTokens, SpecialActionParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("switch off: %v", err)
	}
	if g.SubtypeForEffect(me.ID, ttCard(t, g, myJunk), "Food") {
		t.Error("switched off, my Junk token is still a Food")
	}
	offers = g.SpecialActionsOfferedLocked(me.ID, ttCard(t, g, bin), ZoneBattlefield)
	if len(offers) != 1 || offers[0].Label != "Treat Food and Junk tokens as each other" {
		t.Errorf("offers after switching off %+v", offers)
	}
	restored := strictRestoreMidPrompt(t, g)
	if got := restored.Seats[0].DeclinedTokenTreatments; len(got) != 1 || got[0] != "food|junk" {
		t.Fatalf("restored choice %v, want [food|junk]", got)
	}
	if restored.SubtypeForEffect(me.ID, ttCard(t, restored, myJunk), "Food") {
		t.Error("restored, the switched-off treatment applies")
	}
	if err := restored.PerformSpecialAction(me.ID, bin, SpecialActionTreatTokens, SpecialActionParams{}); err != nil {
		t.Fatalf("switch on: %v", err)
	}
	if !restored.SubtypeForEffect(me.ID, ttCard(t, restored, myJunk), "Food") || restored.Seats[0].DeclinedTokenTreatments != nil {
		t.Error("switched back on, my Junk token is not a Food")
	}
	if err := restored.PerformSpecialAction(me.ID, bin, SpecialActionTreatTokens, SpecialActionParams{Cost: "{1}"}); !errors.Is(err, ErrInvalidParam) {
		t.Errorf("a cost on the switch: %v, want invalid parameter", err)
	}
	// The permanent leaves: nothing is treated.
	restored.WithWriteLock(func() { restored.Battlefield.Remove(bin) })
	if restored.SubtypeForEffect(me.ID, ttCard(t, restored, myJunk), "Food") {
		t.Error("with the permanent gone, my Junk token is still a Food")
	}
}

// The turn tallies record a token under the paired subtype it lacked, and
// count it for a player who treats the pair when asked.
func TestTokenTreatmentCountsSacrificedAndEnteredTokens(t *testing.T) {
	g, bin, myJunk, _, oppJunk, _ := tokenTreatmentGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		g.recordSacrificedSubtypesLocked(me.ID, findBattlefieldCard(g, myJunk))
		g.recordEnteredSubtypesLocked(opp.ID, findBattlefieldCard(g, oppJunk))
	})
	if n := g.SacrificedWithSubtypeThisTurn(me.ID, "Food"); n != 1 {
		t.Errorf("sacrificed Foods %d, want 1 (the Junk token)", n)
	}
	if n := g.SacrificedWithSubtypeThisTurn(me.ID, "Junk"); n != 1 {
		t.Errorf("sacrificed Junk %d, want 1", n)
	}
	if n := g.EnteredWithSubtypeThisTurn(opp.ID, "Food"); n != 0 {
		t.Errorf("the opponent's entered Foods %d, want 0 (no treatment of theirs)", n)
	}
	if err := g.PerformSpecialAction(me.ID, bin, SpecialActionTreatTokens, SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	if n := g.SacrificedWithSubtypeThisTurn(me.ID, "Food"); n != 0 {
		t.Errorf("switched off, sacrificed Foods %d, want 0", n)
	}
}

// A forage's or a "sacrifice a Food" payment's Food is read by its payer.
func TestTokenTreatmentReachesAPaymentsFood(t *testing.T) {
	g, _, myJunk, _, oppJunk, _ := tokenTreatmentGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	q := FoodQuery()
	var mine, theirs, plainRead bool
	g.WithWriteLock(func() {
		mine = q.matchesForLocked(g, me, findBattlefieldCard(g, myJunk))
		theirs = q.matchesForLocked(g, opp, findBattlefieldCard(g, oppJunk))
		plainRead = q.matchesLocked(g, findBattlefieldCard(g, myJunk))
	})
	if !mine {
		t.Error("my Junk token does not pay my Food")
	}
	if theirs || plainRead {
		t.Error("a Junk token pays a Food for a player who treats nothing")
	}
	spec := foodSacrificeSpec()
	if !spec.CardOK(g, me, ttCard(t, g, myJunk), ZoneBattlefield) || spec.CardOK(g, opp, ttCard(t, g, oppJunk), ZoneBattlefield) {
		t.Error("the cast permission's Food sacrifice ignores its payer")
	}
}

// An EventLTB's token is read as it last existed.
func TestTokenTreatmentReadsALeftTokenByItsLastKnownSubtypes(t *testing.T) {
	g, _, myJunk, _, _, _ := tokenTreatmentGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	c := ttCard(t, g, myJunk)
	ev := Event{Kind: EventLTB, CardID: myJunk, LastKnownTypes: []string{"Artifact"}, LastKnownSubtypes: []string{"Junk"}}
	if !g.TokenTreatedAsLeftForEffect(me, ev, c, "Food") {
		t.Error("the Junk token that left is no Food to me")
	}
	if g.TokenTreatedAsLeftForEffect(opp, ev, c, "Food") {
		t.Error("the Junk token that left is a Food to the opponent")
	}
	ev.LastKnownSubtypes = []string{"Clue"}
	if g.TokenTreatedAsLeftForEffect(me, ev, c, "Food") {
		t.Error("a token that left as a Clue is read as a Food")
	}
}
