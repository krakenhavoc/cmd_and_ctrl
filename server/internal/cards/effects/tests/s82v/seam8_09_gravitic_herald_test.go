package testss82v

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// seam8_09_gravitic_herald_test.go — Gravitic Herald (S82 seam S8-09,
// #6479): "seek a nonland permanent card with mana value 3 or less. That
// card gains warp {0} until end of turn. You lose 2 life."

const s809HeraldOracle = "07d1dac8-87c8-4b9b-8851-626a638ad856"

func TestS809GraviticHeraldSeeksAndTheCardWarpsForZero(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	var ids []game.Card
	g.WithWriteLock(func() {
		got := effectstest.GsSetLibrary(me,
			game.Card{Name: "Big Rock", TypeLine: "Artifact", ManaCost: "{5}"},
			game.Card{Name: "Bolt", TypeLine: "Instant", ManaCost: "{R}"},
			game.Card{Name: "Small Rock", TypeLine: "Artifact", ManaCost: "{3}"},
			game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
		)
		for _, id := range got {
			ids = append(ids, game.Card{InstanceID: id})
		}
	})
	rock := ids[2].InstanceID
	other := effectstest.AvB1Hand(me, game.Card{Name: "Other Rock", TypeLine: "Artifact", ManaCost: "{2}"})
	life := me.Life
	effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Gravitic Herald", TypeLine: "Creature — Human Soldier", ManaCost: "{3}{B}", OracleID: s809HeraldOracle, Power: 2, Toughness: 4})
	effectstest.B21SettleStack(t, g)
	if !me.Hand.Contains(rock) {
		t.Fatal("the seek did not find the only nonland permanent card with mana value 3 or less")
	}
	if me.Life != life-2 {
		t.Errorf("life %d, want %d", me.Life, life-2)
	}
	if err := g.CastSpell(me.ID, other, game.CastSpellParams{Strict: true, AlternativeCost: game.GrantedAltCostWarp}); err == nil {
		t.Error("another card in hand warped for {0}")
	}
	if err := g.CastSpell(me.ID, rock, game.CastSpellParams{Strict: true, AlternativeCost: game.GrantedAltCostWarp}); err != nil {
		t.Fatalf("the sought card warps for {0}: %v", err)
	}
	effectstest.B21SettleStack(t, g)
	if !g.Battlefield.Contains(rock) {
		t.Fatal("the warped card did not enter")
	}
	effectstest.AdvanceThroughEndStep(t, g)
	effectstest.B21SettleStack(t, g)
	if g.Battlefield.Contains(rock) || !g.Exile.Contains(rock) {
		t.Error("the warped card is not exiled at the next end step")
	}
}

func TestS809GraviticHeraldWarpEndsWithTheTurnAndLosesLifeWithNoFind(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	var rock = effectstest.AvB1Hand(me, game.Card{Name: "Spare", TypeLine: "Artifact", ManaCost: "{1}"})
	g.WithWriteLock(func() {
		got := effectstest.GsSetLibrary(me, game.Card{Name: "Small Rock", TypeLine: "Artifact", ManaCost: "{3}"})
		rock = got[0]
	})
	effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Gravitic Herald", TypeLine: "Creature — Human Soldier", ManaCost: "{3}{B}", OracleID: s809HeraldOracle, Power: 2, Toughness: 4})
	effectstest.B21SettleStack(t, g)
	if !me.Hand.Contains(rock) {
		t.Fatal("not sought")
	}
	next := (g.Turn.ActiveSeat + 1) % len(g.Seats)
	effectstest.AdvanceToUpkeepOfSeat(t, g, next)
	live := 0
	g.WithWriteLock(func() {
		for i := range me.CastPermissions {
			p := &me.CastPermissions[i]
			if p.AltCostKey == game.GrantedAltCostWarp && g.CastPermissionActiveForEffect(p, me.ID) {
				live++
			}
		}
	})
	if live != 0 {
		t.Errorf("%d granted warp permissions still live on the next turn", live)
	}

	// Nothing to find: still lose 2 life.
	g2 := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g2)
	me2 := g2.Seats[g2.Turn.ActiveSeat]
	g2.WithWriteLock(func() { effectstest.GsSetLibrary(me2, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"}) })
	life := me2.Life
	effectstest.EnterCard(t, g2, me2.ID, game.Card{Name: "Gravitic Herald", TypeLine: "Creature — Human Soldier", ManaCost: "{3}{B}", OracleID: s809HeraldOracle, Power: 2, Toughness: 4})
	effectstest.B21SettleStack(t, g2)
	if me2.Life != life-2 {
		t.Errorf("life %d with nothing to seek, want %d", me2.Life, life-2)
	}
}
