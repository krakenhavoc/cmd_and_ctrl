package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// werewhat_test.go — Werewhat (Mystery Booster 2, S82 GAP12, #5465):
//
//	"Daybound
//	 As Werewhat enters the battlefield, you may exile a creature card from
//	 your graveyard or hand. If you do, that card becomes this creature's
//	 back face and that back face has nightbound. If you exiled a card from
//	 your hand this way, draw a card."
//
// Owner answer Q36: the exiled card stays in exile the whole time;
// Werewhat's back face uses that card's face; when Werewhat leaves the
// battlefield the card stays in exile and Werewhat leaves alone.

const (
	werewhatOracle  = "660ac55e-023e-4153-bfc1-42995cb9cd77"
	wwDrakeOracle   = "d6ffdaf0-ac08-4de9-bbce-2eab2f86bcca" // Wind Drake: flying
	wwAngelOracle   = "4b7ac066-e5c7-43e6-9e7e-2739b24a905d" // Serra Angel: flying, vigilance
	wwDrakePrinting = "11111111-2222-3333-4444-555555555555"
	wwHostPrinting  = "eed63226-bf02-4765-bb51-4673ad42b615"
)

func TestWerewhatIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(werewhatOracle)
	if !ok {
		t.Fatal("Werewhat is not registered")
	}
	if spec.Name != "Werewhat" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// wwDrake is a Wind Drake card owned by p.
func wwDrake(p *game.Player) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: "Wind Drake", TypeLine: "Creature — Drake", ManaCost: "{2}{U}",
		Colors: []string{"U"}, Power: 2, Toughness: 2, Keywords: []string{"flying"}, OracleID: wwDrakeOracle,
		ScryfallID: wwDrakePrinting, Owner: p.ID, Controller: p.ID}
}

// wwCast casts Werewhat from the active seat's hand with {3}{G} and passes
// priority so it resolves (and its entry asks).
func wwCast(t *testing.T, g *game.Game) (uuid.UUID, *game.Player) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Werewhat", TypeLine: "Creature — Werewolf", ManaCost: "{3}{G}",
		Colors: []string{"G"}, Power: 4, Toughness: 3, Keywords: []string{"daybound"}, OracleID: werewhatOracle,
		ScryfallID: wwHostPrinting, Layout: "normal", Owner: me.ID, Controller: me.ID})
	effectstest.FillPoolColored(me, "G", 4)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast Werewhat: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id, me
}

func wwPermanent(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok {
		t.Fatal("Werewhat is not on the battlefield")
	}
	return c
}

func wwPrompt(g *game.Game, me uuid.UUID) *game.PendingChoice {
	return effectstest.EntryChoiceOfKind(g, game.PendingChoiceEntryExileFromGraveyardOrHand, me)
}

func wwNight(g *game.Game) { g.WithWriteLock(func() { g.BecomeNightForEffect() }) }
func wwDay(g *game.Game)   { g.WithWriteLock(func() { g.BecomeDayForEffect() }) }

// CR 614.12: the choice is made before Werewhat is on the battlefield, over
// the creature cards in its controller's graveyard and hand only.
func TestWerewhatOffersCreatureCardsFromYourGraveyardAndHandBeforeItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	graveBear := wwDrake(me)
	me.Graveyard.PushTop(graveBear)
	handBear := wwDrake(me)
	me.Hand.PushTop(handBear)
	sorcery := game.Card{InstanceID: uuid.New(), Name: "Old Sorcery", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID}
	me.Graveyard.PushTop(sorcery)
	handLand := game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(handLand)
	theirs := wwDrake(opp)
	opp.Graveyard.PushTop(theirs)

	id, _ := wwCast(t, g)
	c := wwPrompt(g, me.ID)
	if c == nil {
		t.Fatal("Werewhat did not ask which creature card to exile")
	}
	if _, ok := effectstest.BattlefieldCard(g, id); ok {
		t.Fatal("Werewhat entered before the choice (CR 614.12)")
	}
	if c.ChooseMin != 0 || c.ChooseMax != 1 {
		t.Errorf("bounds %d..%d, want 0..1 (you may exile a card)", c.ChooseMin, c.ChooseMax)
	}
	offered := map[uuid.UUID]bool{}
	for _, cand := range c.ChooseCards {
		offered[cand] = true
	}
	if len(offered) != 2 || !offered[graveBear.InstanceID] || !offered[handBear.InstanceID] {
		t.Errorf("candidates %v, want the creature card in my graveyard and the one in my hand", c.ChooseCards)
	}
	if offered[sorcery.InstanceID] || offered[handLand.InstanceID] || offered[theirs.InstanceID] || offered[id] {
		t.Error("a noncreature card, another player's card or Werewhat itself was offered")
	}
}

// The graveyard card becomes the back face; it stays in exile; nothing is
// drawn. Night turns Werewhat into that card's face with nightbound and the
// card's own abilities (its catalog row), its mana value still Werewhat's
// (CR 712.8e); day turns it back (CR 702.145).
func TestWerewhatTakesAGraveyardCardAsItsBackFaceAndTurnsOverAtNight(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	drake := wwDrake(me)
	me.Graveyard.PushTop(drake)
	handBefore := len(me.Hand.Cards)

	id, _ := wwCast(t, g)
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntryExileFromGraveyardOrHand, me.ID, drake.InstanceID)
	if !g.Exile.Contains(drake.InstanceID) {
		t.Fatal("the named card was not exiled")
	}
	if len(me.Hand.Cards) != handBefore {
		t.Errorf("hand %d, want %d: a card from the graveyard draws nothing", len(me.Hand.Cards), handBefore)
	}
	ww := wwPermanent(t, g, id)
	if len(ww.Faces) != 2 || ww.Layout != game.LayoutTransform || ww.ActiveFace != 0 {
		t.Fatalf("faces %d layout %q active %d, want a two-faced transform card front up", len(ww.Faces), ww.Layout, ww.ActiveFace)
	}
	if !g.IsDay() {
		t.Error("daybound did not make it day (CR 702.145d)")
	}
	if ww.Name != "Werewhat" || game.CatalogKey(ww) != werewhatOracle {
		t.Errorf("front face %q key %q, want Werewhat's", ww.Name, game.CatalogKey(ww))
	}
	if got := game.BorrowedFaceArt(&ww, 1); got != wwDrakePrinting {
		t.Errorf("back face art %q, want the drake's printing %q", got, wwDrakePrinting)
	}

	wwNight(g)
	ww = wwPermanent(t, g, id)
	if ww.ActiveFace != 1 || ww.Name != "Wind Drake" || ww.Power != 2 || ww.Toughness != 2 {
		t.Fatalf("at night: face %d %q %d/%d, want the drake's face", ww.ActiveFace, ww.Name, ww.Power, ww.Toughness)
	}
	if game.CatalogKey(ww) != wwDrakeOracle {
		t.Errorf("back face key %q, want the drake's own row %q", game.CatalogKey(ww), wwDrakeOracle)
	}
	if !game.HasKeyword(&ww, "flying") || !game.HasKeyword(&ww, game.KeywordNightbound) || game.HasKeyword(&ww, game.KeywordDaybound) {
		t.Errorf("back face abilities %v, want flying and nightbound, no daybound", ww.Effective().Abilities)
	}
	if ww.ManaValue() != 4 {
		t.Errorf("mana value %d, want 4: the front face's (CR 712.8e)", ww.ManaValue())
	}
	if !ww.HasColor("U") || ww.HasColor("G") {
		t.Errorf("back face colours %v, want blue only", ww.Colors)
	}
	if !g.Exile.Contains(drake.InstanceID) {
		t.Error("the borrowed card left exile (Q36: it stays there)")
	}

	wwDay(g)
	ww = wwPermanent(t, g, id)
	if ww.ActiveFace != 0 || ww.Name != "Werewhat" || ww.Power != 4 {
		t.Errorf("by day: face %d %q %d, want Werewhat again", ww.ActiveFace, ww.Name, ww.Power)
	}
}

// "If you exiled a card from your hand this way, draw a card."
func TestWerewhatDrawsWhenTheCardCameFromYourHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	drake := wwDrake(me)
	me.Hand.PushTop(drake)
	top := game.Card{InstanceID: uuid.New(), Name: "Top Card", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID}
	me.Library.PushTop(top)

	id, _ := wwCast(t, g)
	if me.Hand.Contains(top.InstanceID) {
		t.Fatal("the top card was drawn before the choice")
	}
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntryExileFromGraveyardOrHand, me.ID, drake.InstanceID)
	if !g.Exile.Contains(drake.InstanceID) || me.Hand.Contains(drake.InstanceID) {
		t.Fatal("the card named from the hand was not exiled")
	}
	if !me.Hand.Contains(top.InstanceID) {
		t.Error("exiling a card from the hand did not draw a card")
	}
	if ww := wwPermanent(t, g, id); len(ww.Faces) != 2 || ww.Faces[1].Name != "Wind Drake" {
		t.Errorf("faces %+v, want the drake as the back face", ww.Faces)
	}
}

// Declining leaves Werewhat a single-faced card: it can't transform (CR
// 701.27c, 712.9) and nothing is drawn, but daybound still makes it day.
func TestWerewhatThatExilesNothingHasNoBackFace(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	drake := wwDrake(me)
	me.Hand.PushTop(drake)
	top := game.Card{InstanceID: uuid.New(), Name: "Top Card", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID}
	me.Library.PushTop(top)

	id, _ := wwCast(t, g)
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntryExileFromGraveyardOrHand, me.ID)
	ww := wwPermanent(t, g, id)
	if len(ww.Faces) != 0 || !me.Hand.Contains(drake.InstanceID) || me.Hand.Contains(top.InstanceID) {
		t.Fatal("declining exiled, drew or gave a back face")
	}
	if !g.IsDay() {
		t.Error("daybound did not make it day")
	}
	wwNight(g)
	if ww = wwPermanent(t, g, id); ww.ActiveFace != 0 || ww.Name != "Werewhat" {
		t.Errorf("at night: face %d %q, want Werewhat unchanged (nothing to transform into)", ww.ActiveFace, ww.Name)
	}
}

// CR 702.145b: entering at night with a back face, it enters transformed.
func TestWerewhatEntersTransformedAtNight(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	drake := wwDrake(me)
	me.Graveyard.PushTop(drake)
	wwNight(g)

	id, _ := wwCast(t, g)
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntryExileFromGraveyardOrHand, me.ID, drake.InstanceID)
	ww := wwPermanent(t, g, id)
	if ww.ActiveFace != 1 || ww.Name != "Wind Drake" {
		t.Errorf("face %d %q, want it to enter back face up at night", ww.ActiveFace, ww.Name)
	}
	if !g.IsNight() {
		t.Error("it stopped being night")
	}
}

// Q36: Werewhat leaves the battlefield alone, as the single-faced card it is,
// and the borrowed card stays in exile.
func TestWerewhatLeavesAloneAndTheBorrowedCardStaysInExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	drake := wwDrake(me)
	me.Graveyard.PushTop(drake)

	id, _ := wwCast(t, g)
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntryExileFromGraveyardOrHand, me.ID, drake.InstanceID)
	wwNight(g)
	if ww := wwPermanent(t, g, id); ww.ActiveFace != 1 {
		t.Fatal("setup: Werewhat did not transform at night")
	}
	var err error
	g.WithWriteLock(func() { err = g.DestroyPermanentForEffect(id) })
	if err != nil {
		t.Fatalf("destroy: %v", err)
	}
	var dead game.Card
	found := false
	for _, c := range me.Graveyard.Cards {
		if c.InstanceID == id {
			dead, found = c, true
		}
	}
	if !found {
		t.Fatal("Werewhat is not in its owner's graveyard")
	}
	if dead.Name != "Werewhat" || len(dead.Faces) != 0 || dead.Layout != "normal" || dead.ActiveFace != 0 || game.CatalogKey(dead) != werewhatOracle {
		t.Errorf("in the graveyard: %q faces %d layout %q face %d key %q, want the single-faced Werewhat",
			dead.Name, len(dead.Faces), dead.Layout, dead.ActiveFace, game.CatalogKey(dead))
	}
	if dead.Power != 4 || dead.Toughness != 3 || !dead.HasColor("G") || dead.HasColor("U") {
		t.Errorf("in the graveyard: %d/%d %v, want Werewhat's own 4/3 green", dead.Power, dead.Toughness, dead.Colors)
	}
	if !g.Exile.Contains(drake.InstanceID) || me.Graveyard.Contains(drake.InstanceID) {
		t.Error("the borrowed card left exile with Werewhat (Q36: it stays in exile)")
	}
}
