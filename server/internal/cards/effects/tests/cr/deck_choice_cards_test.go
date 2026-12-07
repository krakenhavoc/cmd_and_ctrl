package testscr

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 seam S9-07 (#6479): cards that read the choice their owner made for
// them while building the deck (game.Card.DeckChoices).

const (
	crypticSpiresOracle      = "6d6a25fb-0432-4c7d-b0e6-e787ddc71218"
	unknownEventShoresOracle = "625b6f34-50d5-4195-96a2-2b03ecfa534f"
)

// deckChoiceLand puts a land card with a deck choice in seat 0's hand,
// plays it, and returns its ID.
func deckChoiceLand(t *testing.T, g *game.Game, name, oracle string, choice ...string) uuid.UUID {
	t.Helper()
	effectstest.AangAdvanceToMain(t, g, 0)
	p := g.Seats[0]
	id := uuid.New()
	p.Hand.PushTop(game.Card{
		InstanceID: id, Name: name, TypeLine: "Land", OracleID: oracle,
		Owner: p.ID, Controller: p.ID, DeckChoices: choice,
	})
	if err := g.CastSpell(p.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("play %s: %v", name, err)
	}
	return id
}

// Cryptic Spires enters tapped and taps for either circled colour, as one
// two-option pick; an uncircled colour is refused.
func TestCrypticSpiresTapsForEitherCircledColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	spires := deckChoiceLand(t, g, "Cryptic Spires", crypticSpiresOracle, "U", "R")
	if !effectstest.B13Tapped(t, g, spires) {
		t.Error("Cryptic Spires entered untapped")
	}
	effectstest.Untap(g, spires)
	if err := g.ActivateManaAbility(me.ID, spires, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	pick := effectstest.PendingOfKind(g, game.PendingChoiceMana)
	if pick == nil || !reflect.DeepEqual(pick.ColorOptions, []string{"U", "R"}) {
		t.Fatalf("mana pick = %+v, want {U} or {R}", pick)
	}
	if err := g.ResolveManaChoice(pick.ID, me.ID, "G"); err == nil {
		t.Error("an uncircled colour was accepted")
	}
	if err := g.ResolveManaChoice(pick.ID, me.ID, "R"); err != nil {
		t.Fatalf("ResolveManaChoice: %v", err)
	}
	if got := effectstest.PoolColors(me); !reflect.DeepEqual(got, []string{"R"}) {
		t.Errorf("pool = %v, want [R]", got)
	}
}

// Unknown Event Shores: {T} adds the chosen colour straight into the pool;
// {1}, {T} adds any colour.
func TestUnknownEventShoresTapsForTheChosenColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	shores := deckChoiceLand(t, g, "Unknown Event Shores", unknownEventShoresOracle, "G")
	if effectstest.B13Tapped(t, g, shores) {
		t.Error("Unknown Event Shores entered tapped")
	}
	if err := g.ActivateManaAbility(me.ID, shores, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	if p := effectstest.PendingOfKind(g, game.PendingChoiceMana); p != nil {
		t.Fatalf("a one-colour ability asked %+v", p)
	}
	if got := effectstest.PoolColors(me); !reflect.DeepEqual(got, []string{"G"}) {
		t.Errorf("pool = %v, want [G]", got)
	}

	// The second ability costs {1}: with the {G} in the pool it pays and
	// offers any colour.
	effectstest.Untap(g, shores)
	if err := g.ActivateManaAbility(me.ID, shores, 1, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("ActivateManaAbility {1},{T}: %v", err)
	}
	pick := effectstest.PendingOfKind(g, game.PendingChoiceMana)
	if pick == nil || !reflect.DeepEqual(pick.ColorOptions, game.AllColors) {
		t.Fatalf("mana pick = %+v, want any colour", pick)
	}
	if err := g.ResolveManaChoice(pick.ID, me.ID, "B"); err != nil {
		t.Fatalf("ResolveManaChoice: %v", err)
	}
	if got := effectstest.PoolColors(me); !reflect.DeepEqual(got, []string{"B"}) {
		t.Errorf("pool = %v, want [B] (the {G} paid the {1})", got)
	}
}

// A card no deck named a choice for (a copy, a test card) taps for nothing.
func TestDeckChoiceLandWithNoChoiceAddsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	shores := deckChoiceLand(t, g, "Unknown Event Shores", unknownEventShoresOracle)
	_ = g.ActivateManaAbility(me.ID, shores, 0, game.ManaAbilityParams{})
	if got := effectstest.PoolColors(me); len(got) != 0 {
		t.Errorf("pool = %v, want empty", got)
	}
}
