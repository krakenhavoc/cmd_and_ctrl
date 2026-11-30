package testsp

import (
	"errors"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// pili_pala_test.go — #5458 (S82): "{2}, {Q}: Add one mana of any color."

const piliPalaOracle = "ad97333e-733c-402f-8ca3-e836c96b843c"

// The clause it was skipped for: tapped (by attacking, say), it pays {2}
// and untaps for one mana of any color; untapped it can't pay {Q}
// (CR 107.6).
func TestPiliPalaUntapsForManaOfAnyColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	pala := effectstest.B12Push(g, me.ID, "Pili-Pala", "Artifact Creature — Scarecrow", piliPalaOracle, 1, 1)
	effectstest.FillPoolColored(me, "C", 2)
	if err := g.ActivateManaAbility(me.ID, pala, 0, game.ManaAbilityParams{Colors: []string{"B"}}); !errors.Is(err, game.ErrNotTapped) {
		t.Fatalf("untapped Pili-Pala: err = %v, want ErrNotTapped", err)
	}
	if me.ManaPool.Total() != 2 {
		t.Fatalf("a refused activation spent mana: %v", me.ManaPool)
	}
	effectstest.TapForTest(t, g, pala)
	if err := g.ActivateManaAbility(me.ID, pala, 0, game.ManaAbilityParams{Colors: []string{"B"}}); err != nil {
		t.Fatalf("tapped Pili-Pala: %v", err)
	}
	if effectstest.B16Tapped(t, g, pala) {
		t.Error("{Q} did not untap Pili-Pala")
	}
	if me.ManaPool.CountColor("B") != 1 || me.ManaPool.Total() != 1 {
		t.Errorf("pool = %v, want {2} spent and one {B}", me.ManaPool)
	}
	// Untapped again, it can't pay {Q} a second time.
	effectstest.FillPoolColored(me, "C", 2)
	if err := g.ActivateManaAbility(me.ID, pala, 0, game.ManaAbilityParams{Colors: []string{"B"}}); !errors.Is(err, game.ErrNotTapped) {
		t.Errorf("second activation while untapped: err = %v, want ErrNotTapped", err)
	}
}

func TestPiliPalaRowAndFlying(t *testing.T) {
	rows := game.ManaAbilitiesForCard(game.Card{OracleID: piliPalaOracle, Name: "Pili-Pala", TypeLine: "Artifact Creature — Scarecrow"})
	if len(rows) != 1 || !rows[0].UntapCost || rows[0].TapCost || rows[0].ManaCost != "{2}" || rows[0].Produced != "{W|U|B|R|G}" {
		t.Fatalf("rows = %+v, want one {2}, {Q} any-colour row", rows)
	}
	g := effectstest.NewCatalogGame(t)
	pala := effectstest.B12Push(g, g.Seats[0].ID, "Pili-Pala", "Artifact Creature — Scarecrow", piliPalaOracle, 1, 1)
	if !effectstest.P1g2HasKeyword(g, pala, "flying") {
		t.Error("Pili-Pala has no flying")
	}
}
