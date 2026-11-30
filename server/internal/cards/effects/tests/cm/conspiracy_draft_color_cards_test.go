package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Regicide and Paliano, the High City read the colours chosen as they
// were drafted (#6102, CR 905.2b).

const (
	cdRegicideOracle = "db8e3c05-12d6-41f6-8cc7-e64c863fca58"
	cdPalianoOracle  = "cf682012-de36-4ab4-ad94-c3c0fd7bce3f"
)

func TestConspiracyDraftColorCardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{cdRegicideOracle: "Regicide", cdPalianoOracle: "Paliano, the High City"} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v, %v", name, spec.Name, ok)
		}
	}
}

func colorsNoted(g *game.Game, player uuid.UUID, card string, cols ...string) {
	rec := &game.DraftRecord{}
	for _, c := range cols {
		rec.Notes = append(rec.Notes, game.DraftNote{Card: card, Kind: game.DraftNoteColor, Values: []string{c}})
	}
	g.SetDraftRecordForTest(player, rec)
}

func colored(g *game.Game, owner uuid.UUID, name string, colors ...string) uuid.UUID {
	id := effectstest.B12Creature(g, owner, name, "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].Colors = colors
			}
		}
	})
	return id
}

// Regicide destroys a creature of a chosen colour and can't target one of
// another colour.
func TestRegicideDestroysACreatureOfAChosenColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	foe := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	colorsNoted(g, me.ID, "Regicide", "B", "G", "W")
	green := colored(g, foe.ID, "Green", "G")
	red := colored(g, foe.ID, "Red", "R")
	if err := effectstest.CastCatalogSpellErr(t, g, "Regicide", "Instant", cdRegicideOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: red}}); err == nil {
		t.Fatal("Regicide targeted a red creature with B G W chosen")
	}
	effectstest.CastCatalogSpell(t, g, "Regicide", "Instant", cdRegicideOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: green}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(green) {
		t.Fatal("the green creature survived")
	}
}

// Outside a draft no colour was chosen: nothing is a legal target.
func TestRegicideOutsideADraftHasNoTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	foe := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	green := colored(g, foe.ID, "Green", "G")
	if err := effectstest.CastCatalogSpellErr(t, g, "Regicide", "Instant", cdRegicideOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: green}}); err == nil {
		t.Fatal("Regicide with nothing chosen targeted a creature")
	}
}

// Paliano taps for a chosen colour, and not another.
func TestPalianoTapsForAChosenColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	colorsNoted(g, me.ID, "Paliano, the High City", "U", "R")
	land := effectstest.PushPermanentForTest(g, me.ID, "Paliano, the High City", cdPalianoOracle, "Legendary Land")
	if err := g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{Colors: []string{"G"}}); err == nil {
		t.Fatal("Paliano made green with U and R chosen")
	}
	if err := g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{Colors: []string{"R"}}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	if u := me.ManaPool.Units(); len(u) != 1 || u[0].Color != "R" {
		t.Fatalf("pool %v, want {R}", me.ManaPool)
	}
}

// Outside a draft it taps for nothing.
func TestPalianoOutsideADraftMakesNoMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	land := effectstest.PushPermanentForTest(g, me.ID, "Paliano, the High City", cdPalianoOracle, "Legendary Land")
	_ = g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{Colors: []string{"W"}})
	if me.ManaPool.Total() != 0 {
		t.Fatalf("pool %v, want empty", me.ManaPool)
	}
}
