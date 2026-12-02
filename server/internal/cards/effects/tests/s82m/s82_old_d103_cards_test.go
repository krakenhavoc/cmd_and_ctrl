package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d103_cards_test.go — Doctor Who, gap batch d103 (#5473, S82).

const d103Doomsday = "01bc8bfa-2e46-4324-a848-cc68bc9330d0"

func TestD103DoomsdayConfluenceIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(d103Doomsday)
	if !ok || spec.Name != "Doomsday Confluence" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Doomsday Confluence is %+v, want registered Full with no caveats", spec)
	}
}

func d103Cast(t *testing.T, g *game.Game, me *game.Player, x int, modes []int) (uuid.UUID, error) {
	t.Helper()
	id := effectstest.B14HandCard(me, "Doomsday Confluence", "Sorcery", d103Doomsday)
	effectstest.AdvanceToMain(t, g)
	mana := "{B}"
	for range 2 * x {
		mana = "{C}" + mana
	}
	effectstest.FloatMana(t, g, me, mana)
	return id, g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: x, Modes: modes})
}

func TestD103DoomsdayConfluenceRepeatsAModeXTimes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	if _, err := d103Cast(t, g, me, 2, []int{1, 1}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Dalek"); n != 2 {
		t.Errorf("%d Daleks, want 2", n)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Dalek" && !effectstest.HasEffectiveKeyword(t, g, c.InstanceID, "menace") {
			t.Error("a Dalek lacks menace")
		}
	}
}

func TestD103DoomsdayConfluenceRefusesTheWrongNumberOfModes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	if _, err := d103Cast(t, g, me, 2, []int{1}); err == nil {
		t.Fatal("X=2 with one mode was accepted")
	}
}

func TestD103DoomsdayConfluenceEdictsAndDiscards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	art := effectstest.B12Creature(g, me.ID, "Golem", "Artifact Creature — Golem", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	spare := effectstest.B14HandCard(opp, "Spare", "Sorcery", "")
	hand := opp.Hand.Size()
	if _, err := d103Cast(t, g, me, 2, []int{0, 2}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, opp.ID, spare)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, bear); ok {
		t.Error("the nonartifact creature was not sacrificed")
	}
	if _, ok := effectstest.BattlefieldCard(g, art); !ok {
		t.Error("an artifact creature was sacrificed to \"nonartifact creature\"")
	}
	if opp.Hand.Size() != hand-1 {
		t.Errorf("the opponent's hand %d, want %d", opp.Hand.Size(), hand-1)
	}
}
