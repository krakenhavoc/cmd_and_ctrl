package testsa

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap84_hybrid_pool_test.go — tap84, #9303. A hybrid pip paid
// from floating mana took the first colour in the pool, even when a held
// card needed it and the other colour paid the pip: {U}{B} floating paid
// Oona's Gatewarden's {U/B} with the {U} beside a held {U} card and lands
// that make no blue. tap78 (#8987) taught the pool's generic pass to keep
// a held card's colour and tap80 (#9052) a twobrid pip; a hybrid pip now
// does the same (autotap_hybrid_keep.go).

const (
	tap84GatewardenOracle = "439f7ac8-19f0-4227-82a7-48294adc2114"
	tap84AjaniOracle      = "37714eb9-a39d-4534-a2d3-27908c418f8a"
)

// tap84PoolBoard is seat 0's main phase with an empty hand, `floating`
// in the pool and the named basics untapped.
func tap84PoolBoard(t *testing.T, floating string, lands ...string) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g, me, _ := effectstest.SpendTable(t)
	g.WithWriteLock(func() {
		me.Hand.Cards = nil
		for _, c := range floating {
			me.ManaPool.AddMana(game.ManaToken{Color: string(c)})
		}
	})
	var ids []uuid.UUID
	for _, n := range lands {
		ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, n, "Basic Land — "+n, "", false))
	}
	return g, me, ids
}

// tap84Floating is the pool, one letter per mana, in W U B R G order.
func tap84Floating(g *game.Game, me *game.Player) string {
	var n [5]int
	g.WithWriteLock(func() {
		for _, tok := range me.ManaPool.Units() {
			if k := strings.Index("WUBRG", tok.Color); k >= 0 {
				n[k]++
			}
		}
	})
	out := ""
	for k, c := range n {
		out += strings.Repeat("WUBRG"[k:k+1], c)
	}
	return out
}

// {U}{B} floating, two Swamps and a Forest, a held {U} sorcery: the {B}
// pays Oona's Gatewarden, the {U} stays, and the held card is cast with it.
func TestFloatingBPaysAHybridBesideAHeldBlueCard(t *testing.T) {
	g, me, lands := tap84PoolBoard(t, "UB", "Swamp", "Swamp", "Forest")
	held := effectstest.HandSpell(me, "Held Blue Sorcery", "Sorcery", "{U}")
	gatewarden := effectstest.HandCardOf(g, me, "Oona's Gatewarden", "Creature — Faerie Soldier", "{U/B}", tap84GatewardenOracle)
	if err := g.CastSpell(me.ID, gatewarden, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Oona's Gatewarden: %v", err)
	}
	if got := tap84Floating(g, me); got != "U" {
		t.Errorf("floating after the Gatewarden = %q, want %q", got, "U")
	}
	for _, id := range lands {
		assertTapped(t, g, id, false, "a land")
	}
	effectstest.ResolveTopOfStack(t, g)
	if err := g.CastSpell(me.ID, held, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("the held {U} sorcery after the Gatewarden: %v", err)
	}
}

// Ajani, Sleeper Agent {1}{G}{G/W/P}{W}, claiming no life, from {G}{G}{W}{W}{W}
// floating beside a held {G}: the {G/W/P} is paid with a {W}, so a {G}
// floats for the held card.
func TestFloatingWPaysAjanisHybridPhyrexianBesideAHeldGreenCard(t *testing.T) {
	g, me, _ := tap84PoolBoard(t, "GGWWW")
	effectstest.HandSpell(me, "Held Green Sorcery", "Sorcery", "{G}")
	ajani := effectstest.HandCardOf(g, me, "Ajani, Sleeper Agent", "Legendary Planeswalker — Ajani", "{1}{G}{G/W/P}{W}", tap84AjaniOracle)
	if err := g.CastSpell(me.ID, ajani, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Ajani: %v", err)
	}
	if got := tap84Floating(g, me); got != "G" {
		t.Errorf("floating after Ajani = %q, want %q", got, "G")
	}
}

// Guard: with nothing held, the pool pays the hybrid in its own order, as
// before: the {U} goes and the {B} floats.
func TestFloatingHybridSpendIsUnchangedWithNothingHeld(t *testing.T) {
	g, me, _ := tap84PoolBoard(t, "UB", "Swamp")
	gatewarden := effectstest.HandCardOf(g, me, "Oona's Gatewarden", "Creature — Faerie Soldier", "{U/B}", tap84GatewardenOracle)
	if err := g.CastSpell(me.ID, gatewarden, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Oona's Gatewarden: %v", err)
	}
	if got := tap84Floating(g, me); got != "B" {
		t.Errorf("floating after the Gatewarden = %q, want %q", got, "B")
	}
}

// Guard: a held card that wants both colours keeps what it can. With {U}{B}
// floating and a held {U} and a held {B}, the pip takes one of them and
// the cast is made.
func TestFloatingHybridStillPaysWhenEveryColourIsHeld(t *testing.T) {
	g, me, _ := tap84PoolBoard(t, "UB")
	effectstest.HandSpell(me, "Held Blue Sorcery", "Sorcery", "{U}")
	effectstest.HandSpell(me, "Held Black Sorcery", "Sorcery", "{B}")
	gatewarden := effectstest.HandCardOf(g, me, "Oona's Gatewarden", "Creature — Faerie Soldier", "{U/B}", tap84GatewardenOracle)
	if err := g.CastSpell(me.ID, gatewarden, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("Oona's Gatewarden: %v", err)
	}
	if got := tap84Floating(g, me); len(got) != 1 {
		t.Errorf("floating after the Gatewarden = %q, want one mana", got)
	}
}
