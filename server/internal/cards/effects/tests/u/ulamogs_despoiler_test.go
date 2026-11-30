package testsu

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ulamogs_despoiler_test.go — Ulamog's Despoiler (#5547, ADR 0170
// amendment 2026-11-30): "As this creature enters, you may put two cards
// your opponents own from exile into their owners' graveyards. If you do,
// this creature enters with four +1/+1 counters on it."

const (
	despoilerOracle    = "e0457123-7ba1-44fa-8e0d-6f1f17534b29"
	despoilerRIPOracle = "087f9ad7-e74f-40e2-8102-1ed2925d0418"
)

func TestUlamogsDespoilerIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(despoilerOracle)
	if !ok {
		t.Fatal("Ulamog's Despoiler is not registered")
	}
	if spec.Name != "Ulamog's Despoiler" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// despoilerTable seats the caster and exiles one card the caster owns and
// one card each of two opponents own.
func despoilerTable(t *testing.T) (g *game.Game, me *game.Player, mine, a, b uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	n := len(g.Seats)
	me = g.Seats[g.Turn.ActiveSeat]
	oppA, oppB := g.Seats[(g.Turn.ActiveSeat+1)%n], g.Seats[(g.Turn.ActiveSeat+2)%n]
	mine = effectstest.CoaxExile(g, me.ID, "My Exiled Card", "Sorcery", false)
	a = effectstest.CoaxExile(g, oppA.ID, "Their Exiled Card", "Instant", false)
	b = effectstest.CoaxExile(g, oppB.ID, "Another Exiled Card", "Creature — Bear", false)
	return g, me, mine, a, b
}

func castDespoiler(t *testing.T, g *game.Game) uuid.UUID {
	t.Helper()
	id := effectstest.CastCatalogSpell(t, g, "Ulamog's Despoiler", "Creature — Eldrazi Processor", despoilerOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func despoilerOwnerGraveyardHas(g *game.Game, id uuid.UUID) bool {
	for _, p := range g.Seats {
		if p.Graveyard.Contains(id) {
			return true
		}
	}
	return false
}

func TestUlamogsDespoilerPutsTwoOpponentsCardsIntoGraveyardsAndEntersWithFourCounters(t *testing.T) {
	g, me, mine, a, b := despoilerTable(t)
	id := castDespoiler(t, g)
	c := effectstest.EntryChoiceOfKind(g, game.PendingChoiceEntryExileToGraveyard, me.ID)
	if c == nil {
		t.Fatal("the Despoiler did not ask")
	}
	if _, ok := effectstest.BattlefieldCard(g, id); ok {
		t.Fatal("the Despoiler entered before the choice (CR 614.12)")
	}
	for _, cand := range c.ChooseCards {
		if cand == mine {
			t.Error("a card I own was offered: \"cards your opponents own\"")
		}
	}
	if len(c.ChooseCards) != 2 || c.ChooseMin != 0 || c.ChooseMax != 2 {
		t.Errorf("candidates %v bounds %d..%d: want the two opponents' cards, 0..2", c.ChooseCards, c.ChooseMin, c.ChooseMax)
	}
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntryExileToGraveyard, me.ID, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	if !despoilerOwnerGraveyardHas(g, a) || !despoilerOwnerGraveyardHas(g, b) {
		t.Error("the two cards are not in their owners' graveyards")
	}
	if !g.Exile.Contains(mine) {
		t.Error("my own exiled card moved")
	}
	if got := effectstest.B12Counter(t, g, id, "+1/+1"); got != 4 {
		t.Errorf("+1/+1 counters = %d, want 4", got)
	}
}

func TestUlamogsDespoilerDecliningEntersWithoutCounters(t *testing.T) {
	g, me, _, a, b := despoilerTable(t)
	id := castDespoiler(t, g)
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntryExileToGraveyard, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(a) || !g.Exile.Contains(b) {
		t.Error("a declined choice moved a card out of exile")
	}
	if got := effectstest.B12Counter(t, g, id, "+1/+1"); got != 0 {
		t.Errorf("+1/+1 counters = %d, want 0", got)
	}
}

// Strict: "two cards" is two. One card is refused and the prompt stays.
func TestUlamogsDespoilerRefusesASingleCard(t *testing.T) {
	g, me, _, a, _ := despoilerTable(t)
	castDespoiler(t, g)
	c := effectstest.EntryChoiceOfKind(g, game.PendingChoiceEntryExileToGraveyard, me.ID)
	if c == nil {
		t.Fatal("the Despoiler did not ask")
	}
	if err := g.ResolveEntryCardChoice(c.ID, me.ID, []uuid.UUID{a}); !errors.Is(err, game.ErrChoiceSetRejected) {
		t.Fatalf("one card: err = %v, want ErrChoiceSetRejected", err)
	}
	if !g.Exile.Contains(a) {
		t.Error("the refused answer moved the card")
	}
	if effectstest.EntryChoiceOfKind(g, game.PendingChoiceEntryExileToGraveyard, me.ID) == nil {
		t.Error("the refused answer consumed the prompt")
	}
}

func TestUlamogsDespoilerWithOneOpponentCardDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.CoaxExile(g, opp.ID, "Lonely", "Sorcery", false)
	effectstest.CoaxExile(g, me.ID, "Mine", "Sorcery", false)
	id := castDespoiler(t, g)
	if effectstest.EntryChoiceOfKind(g, game.PendingChoiceEntryExileToGraveyard, me.ID) != nil {
		t.Fatal("asked with only one card an opponent owns in exile")
	}
	if got := effectstest.B12Counter(t, g, id, "+1/+1"); got != 0 {
		t.Errorf("+1/+1 counters = %d, want 0", got)
	}
}

// "If you do": Rest in Peace exiles the cards instead, so they never
// reach a graveyard and the Despoiler enters without counters.
func TestUlamogsDespoilerRestInPeaceMeansYouDidNot(t *testing.T) {
	g, me, _, a, b := despoilerTable(t)
	effectstest.B12Push(g, me.ID, "Rest in Peace", "Enchantment", despoilerRIPOracle, 0, 0)
	id := castDespoiler(t, g)
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntryExileToGraveyard, me.ID, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	if despoilerOwnerGraveyardHas(g, a) || despoilerOwnerGraveyardHas(g, b) {
		t.Error("a card reached a graveyard under Rest in Peace")
	}
	if got := effectstest.B12Counter(t, g, id, "+1/+1"); got != 0 {
		t.Errorf("+1/+1 counters = %d, want 0: the cards were not put into graveyards", got)
	}
}
