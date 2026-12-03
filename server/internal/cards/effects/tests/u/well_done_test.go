package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func wellDoneVictim(g *game.Game, owner uuid.UUID, rarity string) uuid.UUID {
	var printed *game.PrintedFacts
	if rarity != "" {
		printed = &game.PrintedFacts{SetCode: "x", Rarity: rarity}
	}
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Victim", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 5, Owner: owner, Controller: owner, Printed: printed,
	})
}

func castWellDone(t *testing.T, g *game.Game, target uuid.UUID) {
	t.Helper()
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{R}{R}{R}{R}"); err != nil {
		t.Fatal(err)
	}
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Well Done", TypeLine: "Sorcery", ManaCost: "{2}{R}{R}",
		OracleID: "712fadd9-9805-4b08-9167-eeffd7229d7a", Colors: []string{"R"}, Owner: me.ID, Controller: me.ID})
	err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}}})
	if err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestWellDoneHitsTheControllerOfARareCreature(t *testing.T) {
	for _, tc := range []struct {
		rarity string
		loss   int
	}{{"rare", 3}, {"mythic", 3}, {"common", 0}, {"uncommon", 0}, {"", 0}} {
		g := effectstest.NewCatalogGame(t)
		victim := wellDoneVictim(g, g.Seats[1].ID, tc.rarity)
		before := g.Seats[1].Life
		castWellDone(t, g, victim)
		if got := before - g.Seats[1].Life; got != tc.loss {
			t.Errorf("rarity %q: controller lost %d, want %d", tc.rarity, got, tc.loss)
		}
	}
}

func TestWellDoneDestroysAFiveDamageCreatureAndStillCountsItsRarity(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	victim := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Glass Cannon", TypeLine: "Creature — Bear", Power: 1, Toughness: 5,
		Owner: g.Seats[1].ID, Controller: g.Seats[1].ID, Printed: &game.PrintedFacts{Rarity: "mythic"},
	})
	before := g.Seats[1].Life
	castWellDone(t, g, victim)
	if g.Seats[1].Life != before-3 {
		t.Errorf("life %d, want %d", g.Seats[1].Life, before-3)
	}
}
