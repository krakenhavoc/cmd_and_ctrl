package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// autotap_tap84_krrik_strike_test.go — tap84, #9258. Under K'rrik, Son of
// Yawgmoth every {B}-bearing symbol of a cost can be paid with 2 life
// (ADR 0131). The player says how many; the engine picks which
// (PhyrexianLifePlan). Under the auto-tapper the pool is empty, so it
// struck in printed order, and a {W/B} went before a {B}: Shadewing
// Laureate {W}{W/B}{B} claiming one symbol with two Plains was refused,
// though striking the {B} leaves {W}{W/B} for the Plains. The narrowest
// symbol now goes first.

const (
	tap84KrrikOracle       = "cbe3a4e7-5dbe-4f58-8ee6-a1762b65acfd"
	tap84LaureateOracle    = "53a17d4f-cdbc-4669-a30e-5d5a334cc3c0"
	tap84HonormancerOracle = "3bcf54f8-fcd7-4ec0-b011-92b367411cdb"
	tap84EvelynOracle      = "4ab6f615-1f04-4ed2-88b2-49faa8356dd0"
	tap84ScrublandOracle   = "c8d95ca8-7d12-4072-aeaf-e20f248c7e39"
)

// tap84Board is seat 0's main phase at 20 life with an empty hand, the
// named lands untapped and, when `krrik`, K'rrik on the battlefield.
func tap84Board(t *testing.T, krrik bool, lands ...string) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g, me, _ := effectstest.SpendTable(t)
	g.WithWriteLock(func() { me.Hand.Cards = nil; me.Life = 20 })
	if krrik {
		effectstest.PushCatalogPermanent(g, me.ID, "K'rrik, Son of Yawgmoth", "Legendary Creature — Phyrexian Horror Minion", tap84KrrikOracle, false)
	}
	var ids []uuid.UUID
	for _, n := range lands {
		if n == "Scrubland" {
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, n, "Land — Plains Swamp", tap84ScrublandOracle, false))
			continue
		}
		ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, n, "Basic Land — "+n, "", false))
	}
	return g, me, ids
}

// tap84LeastLife is the smallest Phyrexian life the move list offers for
// a cast of `card`, or -1 when it offers none.
func tap84LeastLife(g *game.Game, me *game.Player, card uuid.UUID) int {
	least := -1
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type != "cast_spell" || m.Source != card {
			continue
		}
		life := 0
		if m.Cost != nil {
			life = m.Cost.PhyrexianLife
		}
		if least < 0 || life < least {
			least = life
		}
	}
	return least
}

// Shadewing Laureate {W}{W/B}{B} with two Plains, claiming one symbol:
// the {B} is struck, the Plains pay {W}{W/B}, and 2 life is paid. The
// move list offers the cast at 2 life, not only at 4.
func TestKrrikLifeClaimStrikesTheBBeforeAHybrid(t *testing.T) {
	g, me, lands := tap84Board(t, true, "Plains", "Plains")
	laureate := effectstest.HandCardOf(g, me, "Shadewing Laureate", "Creature — Bat Cleric", "{W}{W/B}{B}", tap84LaureateOracle)
	if got := tap84LeastLife(g, me, laureate); got != game.PhyrexianLifePerSymbol {
		t.Errorf("least Phyrexian life offered = %d, want %d", got, game.PhyrexianLifePerSymbol)
	}
	if err := g.CastSpell(me.ID, laureate, game.CastSpellParams{Strict: true, AutoTap: true, PhyrexianLife: 1}); err != nil {
		t.Fatalf("cast claiming one symbol: %v", err)
	}
	for _, id := range lands {
		assertTapped(t, g, id, true, "a Plains")
	}
	if me.Life != 20-game.PhyrexianLifePerSymbol {
		t.Errorf("life = %d, want %d", me.Life, 20-game.PhyrexianLifePerSymbol)
	}
}

// Evelyn, the Covetous {2}{U/B}{B}{B/R} with an Island, a Mountain and two
// Forests, claiming one symbol: the {B} goes, and the lands pay the rest.
func TestKrrikLifeClaimPaysEvelynWithoutASwamp(t *testing.T) {
	g, me, _ := tap84Board(t, true, "Island", "Mountain", "Forest", "Forest")
	evelyn := effectstest.HandCardOf(g, me, "Evelyn, the Covetous", "Legendary Creature — Vampire Rogue Noble", "{2}{U/B}{B}{B/R}", tap84EvelynOracle)
	if err := g.CastSpell(me.ID, evelyn, game.CastSpellParams{Strict: true, AutoTap: true, PhyrexianLife: 1}); err != nil {
		t.Fatalf("cast claiming one symbol: %v", err)
	}
}

// Stirring Honormancer {2}{W}{W/B}{B} with Plains, Plains, Scrubland and
// two Forests, claiming one symbol, beside a held {B} card. Struck in
// printed order, the {W/B} went and Scrubland paid the {B}, stranding the
// held card; striking the {B} lets the Plains and Forests pay, and
// Scrubland stays.
func TestKrrikLifeClaimKeepsScrublandForAHeldB(t *testing.T) {
	g, me, lands := tap84Board(t, true, "Plains", "Plains", "Scrubland", "Forest", "Forest")
	g.WithWriteLock(func() { effectstest.HandSpell(me, "Held Black Sorcery", "Sorcery", "{B}") })
	honormancer := effectstest.HandCardOf(g, me, "Stirring Honormancer", "Creature — Rhino Bard", "{2}{W}{W/B}{B}", tap84HonormancerOracle)
	if err := g.CastSpell(me.ID, honormancer, game.CastSpellParams{Strict: true, AutoTap: true, PhyrexianLife: 1}); err != nil {
		t.Fatalf("cast claiming one symbol: %v", err)
	}
	assertTapped(t, g, lands[2], false, "Scrubland")
}

// Guard: claiming nothing under K'rrik pays mana and no life, as before.
func TestKrrikNoClaimStillPaysMana(t *testing.T) {
	g, me, lands := tap84Board(t, true, "Plains", "Plains", "Scrubland")
	laureate := effectstest.HandCardOf(g, me, "Shadewing Laureate", "Creature — Bat Cleric", "{W}{W/B}{B}", tap84LaureateOracle)
	if err := g.CastSpell(me.ID, laureate, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	for _, id := range lands {
		assertTapped(t, g, id, true, "a land")
	}
	if me.Life != 20 {
		t.Errorf("life = %d, want 20", me.Life)
	}
}

// Guard: without K'rrik only printed Phyrexian symbols take life, so a
// claim on the Laureate is refused at the announce gate.
func TestNoKrrikNoLifeForTheLaureate(t *testing.T) {
	g, me, _ := tap84Board(t, false, "Plains", "Plains")
	laureate := effectstest.HandCardOf(g, me, "Shadewing Laureate", "Creature — Bat Cleric", "{W}{W/B}{B}", tap84LaureateOracle)
	if err := g.CastSpell(me.ID, laureate, game.CastSpellParams{Strict: true, AutoTap: true, PhyrexianLife: 1}); err == nil {
		t.Fatal("a claim with no Phyrexian symbol was accepted")
	}
	if me.Life != 20 {
		t.Errorf("life = %d, want 20", me.Life)
	}
}
