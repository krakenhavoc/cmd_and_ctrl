package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7728: GameView.PlayerShields says whom a whole damage shield protects
// and whether only from combat damage, where damage_shields is only the
// banner's label.
func TestPlayerShieldsNameTheProtectedPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	if got := protocol.ViewOfGame(g).PlayerShields; len(got) != 0 {
		t.Fatalf("no shield up, view has %+v", got)
	}
	effectstest.CastSquire(t, g)
	got := protocol.ViewOfGame(g).PlayerShields
	if len(got) != 1 || got[0].Player != me.ID.String() || got[0].CombatOnly {
		t.Fatalf("after Selfless Squire: %+v, want one shield on %s from all damage", got, me.ID)
	}
	// A Fog with a player (Druid's Deliverance): combat damage only.
	g.WithWriteLock(func() { g.PreventCombatDamageThisTurnForEffect(uuid.Nil, opp.ID, "Fog for one") })
	got = protocol.FilterViewFor(protocol.ViewOfGame(g), opp.ID.String()).PlayerShields
	if len(got) != 2 || got[1].Player != opp.ID.String() || !got[1].CombatOnly {
		t.Fatalf("after a combat Fog on the opponent: %+v", got)
	}
	// A plain Fog protects every player: "".
	g.WithWriteLock(func() { g.PreventCombatDamageThisTurnForEffect(uuid.Nil, uuid.Nil, "Fog") })
	got = protocol.ViewOfGame(g).PlayerShields
	if len(got) != 3 || got[2].Player != "" || !got[2].CombatOnly {
		t.Fatalf("after Fog: %+v", got)
	}
}

// A shield against one source, or one on permanents only, decides less
// than "this player takes no damage" and is not listed.
func TestPlayerShieldsLeaveOutPartialShields(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.Pr7Creature(g, opp.ID, "A", 3, "R")
	g.WithWriteLock(func() {
		ref, zone, ok := g.DamageSourceRefLocked(a)
		if !ok {
			t.Fatal("no ref for the source")
		}
		if !g.PreventDamageFromSourceThisTurnForEffect(game.DamageShield{Controller: me.ID, Source: ref, SourceZone: zone, ProtectPlayer: me.ID}) {
			t.Fatal("the one-source shield was not made")
		}
		if !g.PreventDamageFromSourceThisTurnForEffect(game.DamageShield{Controller: me.ID, ProtectTypes: []string{"Creature"}}) {
			t.Fatal("the creatures-only shield was not made")
		}
	})
	if n := len(protocol.ViewOfGame(g).DamageShields); n != 2 {
		t.Fatalf("%d banner lines, want both shields up", n)
	}
	if got := protocol.ViewOfGame(g).PlayerShields; len(got) != 0 {
		t.Fatalf("partial shields listed: %+v", got)
	}
}
