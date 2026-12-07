package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const g003Terror = "b0a4bbfe-cb61-4624-ac83-b50bae352d10"

func TestG003SheoldredsTerrorIsFull(t *testing.T) {
	spec, ok := effects.Lookup(g003Terror)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Sheoldred's Terror: %v %+v", ok, spec)
	}
}

func TestG003SheoldredsTerrorRefusesArgentumCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	mk := func(name, orig string) uuid.UUID {
		c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
		if orig != "" {
			c.Printed = &game.PrintedFacts{OriginalSet: orig, SetCode: "zzz"}
		}
		return effectstest.PushBattlefieldCardWithTimestamp(g, c)
	}
	old := mk("Old", "lea")
	bare := mk("Bare", "")
	// A reprint in a later set: only the first printing counts.
	reprint := mk("Reprint", "mrd")
	if err := effectstest.CastCatalogSpellErr(t, g, "Sheoldred's Terror", "Instant", g003Terror, []game.TargetRef{{Kind: game.TargetCard, ID: reprint}}); err == nil {
		t.Fatal("an Argentum creature was a legal target")
	}
	effectstest.CastCatalogSpell(t, g, "Sheoldred's Terror", "Instant", g003Terror, []game.TargetRef{{Kind: game.TargetCard, ID: old}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Sheoldred's Terror", "Instant", g003Terror, []game.TargetRef{{Kind: game.TargetCard, ID: bare}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(old) || g.Battlefield.Contains(bare) {
		t.Error("a legal target survived")
	}
	if !g.Battlefield.Contains(reprint) {
		t.Error("the Argentum creature was destroyed")
	}
}
