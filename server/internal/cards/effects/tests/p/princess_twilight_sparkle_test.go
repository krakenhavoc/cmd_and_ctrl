package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// princess_twilight_sparkle_test.go — GAP8 seam S8-16 (#6479): Princess
// Twilight Sparkle's anthem and "everypony wins the game".

const ptsOracle = "f430f7b6-6392-4921-a20b-38fa542a49c1"

func TestPrincessTwilightSparkleIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, ptsOracle, "Princess Twilight Sparkle")
}

func ptsBoard(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	pts := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Princess Twilight Sparkle", OracleID: ptsOracle,
		TypeLine: "Legendary Creature — Alicorn", Power: 2, Toughness: 2})
	return g, me, pts
}

func ptsPony(g *game.Game, controller uuid.UUID, name, typeLine string) uuid.UUID {
	return effectstest.ApaPush(g, controller, controller, game.Card{Name: name, TypeLine: typeLine, Power: 1, Toughness: 1})
}

func TestPrincessTwilightSparkleAnthemCoversTheFiveTypesYouControl(t *testing.T) {
	g, me, pts := ptsBoard(t)
	opp := g.Seats[1]
	in := map[string]uuid.UUID{
		"an Alicorn": ptsPony(g, me.ID, "A", "Creature — Alicorn"),
		"a Horse":    ptsPony(g, me.ID, "H", "Creature — Horse"),
		"a Pegasus":  ptsPony(g, me.ID, "P", "Creature — Pegasus"),
		"a Pony":     ptsPony(g, me.ID, "Po", "Legendary Creature — Pony"),
		"a Unicorn":  ptsPony(g, me.ID, "U", "Creature — Unicorn"),
	}
	out := map[string]uuid.UUID{
		"a Bear":                ptsPony(g, me.ID, "B", "Creature — Bear"),
		"an opponent's Unicorn": ptsPony(g, opp.ID, "OU", "Creature — Unicorn"),
	}
	for what, id := range in {
		if p := effectstest.EffectivePower(t, g, id); p != 2 {
			t.Errorf("%s has power %d, want 2", what, p)
		}
	}
	for what, id := range out {
		if p := effectstest.EffectivePower(t, g, id); p != 1 {
			t.Errorf("%s has power %d, want 1", what, p)
		}
	}
	if p := effectstest.EffectivePower(t, g, pts); p != 2 {
		t.Errorf("the Princess pumps herself: power %d", p)
	}
}

func ptsFriends(g *game.Game, controller uuid.UUID, skip string) {
	for _, f := range []struct{ name, line string }{
		{"Applejack", "Legendary Creature — Pony"},
		{"Fluttershy", "Legendary Creature — Pegasus"},
		{"Pinkie Pie", "Legendary Creature — Pony"},
		{"Rainbow Dash", "Legendary Creature — Pegasus"},
		{"Rarity", "Legendary Creature — Unicorn"},
	} {
		if f.name != skip {
			ptsPony(g, controller, f.name, f.line)
		}
	}
}

func TestPrincessTwilightSparkleEveryponyWinsWithAllFiveFriends(t *testing.T) {
	g, me, pts := ptsBoard(t)
	ptsFriends(g, me.ID, "")
	if err := g.Concede(g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	effectstest.ApaMana(me, "W", "U", "B", "R", "G")
	effectstest.ApaActivate(t, g, me, pts, 0, game.ActivateAbilityParams{})
	if g.State != game.StateEnded {
		t.Fatalf("state %s, want ended", g.State)
	}
	o := g.Result()
	if o.Kind != game.OutcomeWin || o.Winner != uuid.Nil || o.Cause != game.OutcomeCauseEffect || o.Source != pts {
		t.Fatalf("outcome %+v", o)
	}
	if got := o.WinnerSeatList(); len(got) != 3 || got[0] != 0 || got[1] != 1 || got[2] != 3 {
		t.Errorf("winning seats %v, want every seat still in the game (0, 1, 3)", got)
	}
}

func TestPrincessTwilightSparkleDoesNothingWithoutAllFive(t *testing.T) {
	for _, missing := range []string{"Applejack", "Rarity"} {
		g, me, pts := ptsBoard(t)
		ptsFriends(g, me.ID, missing)
		// An opponent's copy of the missing friend does not count.
		ptsPony(g, g.Seats[1].ID, missing, "Legendary Creature — Pony")
		effectstest.ApaMana(me, "W", "U", "B", "R", "G")
		effectstest.ApaActivate(t, g, me, pts, 0, game.ActivateAbilityParams{})
		if g.State != game.StateActive {
			t.Fatalf("without %s the game ended: %+v", missing, g.Result())
		}
	}
}

func TestPrincessTwilightSparkleLeavesOutAPlayerWhoCantWin(t *testing.T) {
	g, me, pts := ptsBoard(t)
	ptsFriends(g, me.ID, "")
	// Seat 2's Platinum Angel: its controller's opponents can't win.
	effectstest.ApaPush(g, g.Seats[2].ID, g.Seats[2].ID, game.Card{Name: "Platinum Angel",
		OracleID: "b148578c-c0bf-4785-b97c-4b6f83028008", TypeLine: "Artifact Creature — Angel", Power: 4, Toughness: 4})
	effectstest.ApaMana(me, "W", "U", "B", "R", "G")
	effectstest.ApaActivate(t, g, me, pts, 0, game.ActivateAbilityParams{})
	o := g.Result()
	if o == nil || o.Winner != g.Seats[2].ID || o.WinnerSeats != 0 {
		t.Fatalf("outcome %+v; only the Angel's controller can win", o)
	}
}

func TestPrincessTwilightSparkleCostIsAllFiveColours(t *testing.T) {
	g, me, pts := ptsBoard(t)
	ptsFriends(g, me.ID, "")
	effectstest.ApaMana(me, "W", "U", "B", "R", "C")
	if err := g.ActivateCatalogAbility(me.ID, pts, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated without green mana")
	}
}
