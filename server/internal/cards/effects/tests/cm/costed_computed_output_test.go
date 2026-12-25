package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// costed_computed_output_test.go — tap45 (#8133). A mana ability with a
// mana cost and a computed output ("{2}, {T}: Add {B} for each Swamp you
// control") was never auto-tapped: the costed planner (#2455) refused
// every ProducedFunc, for Doubling Cube's sake, which reads the pool. So
// a cast only Cabal Coffers or Nykthos can pay was refused as unpaid, and
// the player had to float the {2} and click. Now a computed output is
// planned while the payer's pool is empty: Coffers and Nykthos read the
// board, and the Cube, which then doubles nothing, is no source.

const (
	tap45Swamp      = "56719f6a-1a6c-4c0a-8d21-18f7d7350b68"
	tap45Island     = "b2c6aa39-2d2a-459c-a555-fb48ba993373"
	tap45Coffers    = "7358e164-5704-4e78-9b21-6a9bf2a968ce"
	tap45Nykthos    = "84dc18f0-8225-4b40-a165-b10321e41769"
	tap45Cube       = "9afd8f12-0796-4500-aaa3-10b4a46ef6ec"
	tap45Stronghold = "066cd584-773c-4623-be53-8f6feda5a26a"
)

// tap45Board is seat 0's precombat main with an empty hand and the given
// permanents (name, type line, oracle id), none of them summoning sick.
func tap45Board(t *testing.T, perms ...[3]string) (*game.Game, *game.Player, map[string][]uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMainOf(t, g, 0)
	p := g.Seats[0]
	p.Hand.Cards = nil
	ids := map[string][]uuid.UUID{}
	for _, c := range perms {
		ids[c[0]] = append(ids[c[0]], effectstest.PushCatalogPermanent(g, p.ID, c[0], c[1], c[2], false))
	}
	return g, p, ids
}

func tap45Swamps(n int) [][3]string {
	out := make([][3]string, n)
	for i := range out {
		out[i] = [3]string{"Swamp", "Basic Land — Swamp", tap45Swamp}
	}
	return out
}

func tap45Tapped(g *game.Game, id uuid.UUID) bool {
	c := effectstest.FindBattlefieldCardByID(g, id)
	return c != nil && c.Tapped
}

// Five Swamps and Cabal Coffers make eight: two Swamps fund the Coffers'
// {2} for five {B}, and three more Swamps pay the rest.
func TestAutoTapPaysABigCastWithCabalCoffers(t *testing.T) {
	for _, cost := range []string{"{4}{B}{B}", "{6}{B}"} {
		g, p, ids := tap45Board(t, append(tap45Swamps(5), [3]string{"Cabal Coffers", "Land", tap45Coffers})...)
		spell := effectstest.HandSpell(p, "Big Spell", "Sorcery", cost)
		if err := g.CastSpell(p.ID, spell, game.CastSpellParams{AutoTap: true}); err != nil {
			t.Fatalf("%s with five Swamps and Cabal Coffers: %v", cost, err)
		}
		if !tap45Tapped(g, ids["Cabal Coffers"][0]) {
			t.Errorf("%s: Cabal Coffers untapped", cost)
		}
	}
}

// Nykthos's {2} buys mana equal to the devotion to the chosen colour: four
// black pips on the board make four {B}.
func TestAutoTapPaysABigCastWithNykthos(t *testing.T) {
	g, p, ids := tap45Board(t, append(tap45Swamps(4), [3]string{"Nykthos, Shrine to Nyx", "Legendary Land", tap45Nykthos})...)
	g.Battlefield.PushTop(game.Card{
		InstanceID: uuid.New(), Name: "Devotion", TypeLine: "Enchantment", ManaCost: "{B}{B}{B}{B}",
		Owner: p.ID, Controller: p.ID,
	})
	spell := effectstest.HandSpell(p, "Big Spell", "Sorcery", "{4}{B}{B}")
	if err := g.CastSpell(p.ID, spell, game.CastSpellParams{AutoTap: true}); err != nil {
		t.Fatalf("{4}{B}{B} with four Swamps, Nykthos and devotion 4: %v", err)
	}
	if !tap45Tapped(g, ids["Nykthos, Shrine to Nyx"][0]) {
		t.Error("Nykthos untapped")
	}
}

// Guard: a cost the Swamps pay leaves the Coffers alone, as before.
func TestAutoTapLeavesCabalCoffersWhenSwampsPay(t *testing.T) {
	g, p, ids := tap45Board(t, append(tap45Swamps(5), [3]string{"Cabal Coffers", "Land", tap45Coffers})...)
	spell := effectstest.HandSpell(p, "Small Spell", "Sorcery", "{1}{B}")
	if err := g.CastSpell(p.ID, spell, game.CastSpellParams{AutoTap: true}); err != nil {
		t.Fatalf("{1}{B}: %v", err)
	}
	if tap45Tapped(g, ids["Cabal Coffers"][0]) {
		t.Error("Cabal Coffers tapped for a {1}{B} two Swamps pay")
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none", n)
	}
}

// Guard: Doubling Cube reads the pool, so it is planned neither with an
// empty pool (it would double nothing) nor with mana floating. Four
// floating {C} pay the Cube's {3} and the one left doubles to two, so
// {5} is not payable and is refused with nothing tapped.
func TestAutoTapStillNeverPlansDoublingCube(t *testing.T) {
	g, p, ids := tap45Board(t,
		[3]string{"Doubling Cube", "Artifact", tap45Cube},
		[3]string{"Island", "Basic Land — Island", tap45Island},
		[3]string{"Island", "Basic Land — Island", tap45Island},
		[3]string{"Island", "Basic Land — Island", tap45Island},
		[3]string{"Island", "Basic Land — Island", tap45Island},
	)
	small := effectstest.HandSpell(p, "Small Spell", "Sorcery", "{4}")
	if err := g.CastSpell(p.ID, small, game.CastSpellParams{AutoTap: true}); err != nil {
		t.Fatalf("{4} with four Islands: %v", err)
	}
	if tap45Tapped(g, ids["Doubling Cube"][0]) {
		t.Error("Doubling Cube tapped for a {4} four Islands pay")
	}
	g.WithWriteLock(func() { p.ManaPool.AddMana(effectstest.ManaTokens("C", "C", "C", "C")...) })
	big := effectstest.HandSpell(p, "Big Spell", "Instant", "{5}")
	err := g.CastSpell(p.ID, big, game.CastSpellParams{AutoTap: true})
	effectstest.RefusedForMana(t, err, "{5} from four floating {C} and Doubling Cube")
	if tap45Tapped(g, ids["Doubling Cube"][0]) {
		t.Error("Doubling Cube tapped by a refused payment")
	}
}

// The held cards' judge reads the big rows too: a {1} is paid with a basic,
// not with Nykthos's {C} or Cabal Stronghold's, so the held card the big
// row pays stays castable. On develop the plain row was tapped and the
// held card was stranded.
func TestAutoTapKeepsABigManaLandForAHeldCard(t *testing.T) {
	for _, tc := range []struct {
		name  string
		perms [][3]string
		devot string
		held  string
	}{
		{"Nykthos, three Islands, devotion 4", [][3]string{
			{"Nykthos, Shrine to Nyx", "Legendary Land", tap45Nykthos},
			{"Island", "Basic Land — Island", tap45Island},
			{"Island", "Basic Land — Island", tap45Island},
			{"Island", "Basic Land — Island", tap45Island},
		}, "{U}{U}{U}{U}", "{3}{U}"},
		{"Cabal Stronghold, five Swamps", append(tap45Swamps(5),
			[3]string{"Cabal Stronghold", "Land", tap45Stronghold}), "", "{4}{B}{B}"},
	} {
		g, p, _ := tap45Board(t, tc.perms...)
		if tc.devot != "" {
			g.Battlefield.PushTop(game.Card{
				InstanceID: uuid.New(), Name: "Devotion", TypeLine: "Enchantment", ManaCost: tc.devot,
				Owner: p.ID, Controller: p.ID,
			})
		}
		held := effectstest.HandSpell(p, "Held", "Instant", tc.held)
		paid := effectstest.HandSpell(p, "Paid", "Instant", "{1}")
		if err := g.CastSpell(p.ID, paid, game.CastSpellParams{AutoTap: true}); err != nil {
			t.Fatalf("%s: {1}: %v", tc.name, err)
		}
		if err := g.CastSpell(p.ID, held, game.CastSpellParams{AutoTap: true}); err != nil {
			t.Errorf("%s: the held %s after a {1}: %v", tc.name, tc.held, err)
		}
	}
}
