package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// autotap_tap80_twobrid_pool_test.go — tap80, #9149. A twobrid pip
// ({2/R}, CR 107.4e) is one {R} or two mana of any kind. With {B}
// floating and one untapped Plains, the pool's top-up (poolShortfalls)
// credited the {B} only to an {R}, so it asked the planner for {2/R}
// from the Plains alone and refused a cast the {B} and the Plains pay.

// tap80PoolBoard is a main phase with `lands` (basic name → type line)
// on my battlefield, an empty hand and `pool` floating.
func tap80PoolBoard(t *testing.T, pool game.ManaPool, lands ...[2]string) (*game.Game, *game.Player, map[string]uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ids := map[string]uuid.UUID{}
	for _, l := range lands {
		ids[l[0]] = effectstest.PushCatalogPermanent(g, me.ID, l[0], l[1], "", false)
	}
	g.WithWriteLock(func() {
		me.Hand.Cards = nil
		me.ManaPool = pool
	})
	return g, me, ids
}

// tap80Offered is whether the move list offers a cast of `card`.
func tap80Offered(g *game.Game, me *game.Player, card uuid.UUID) bool {
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type == "cast_spell" && m.Source == card {
			return true
		}
	}
	return false
}

var (
	tap80Plains   = [2]string{"Plains", "Basic Land — Plains"}
	tap80Mountain = [2]string{"Mountain", "Basic Land — Mountain"}
)

// {B} floating and a Plains pay {2/R} as {2}: the move list offers it,
// and an AutoTap cast taps the Plains and spends the {B}.
func TestAutoTapPaysATwobridPipWithFloatingManaAndALand(t *testing.T) {
	g, me, ids := tap80PoolBoard(t, game.ManaPool{{Color: "B"}}, tap80Plains)
	c := effectstest.HandCardOf(g, me, "Test Flare", "Sorcery", "{2/R}", "")
	if !tap80Offered(g, me, c) {
		t.Fatal("{2/R} is not offered with {B} floating and a Plains untapped")
	}
	if err := g.CastSpell(me.ID, c, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{2/R}: %v", err)
	}
	if c := effectstest.FindBattlefieldCardByID(g, ids["Plains"]); c == nil || !c.Tapped {
		t.Error("the Plains stayed untapped")
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool %v, want empty", me.ManaPool)
	}
}

// Guard: with a Mountain untapped too, the pip is paid in its colour by
// the Mountain, as before, and the {B} and the Plains are left.
func TestAutoTapStillPaysATwobridPipInItsColourBesideFloatingMana(t *testing.T) {
	g, me, ids := tap80PoolBoard(t, game.ManaPool{{Color: "B"}}, tap80Plains, tap80Mountain)
	c := effectstest.HandCardOf(g, me, "Test Flare", "Sorcery", "{2/R}", "")
	if err := g.CastSpell(me.ID, c, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{2/R}: %v", err)
	}
	if p := effectstest.FindBattlefieldCardByID(g, ids["Plains"]); p == nil || p.Tapped {
		t.Error("the Plains was tapped: the Mountain's {R} pays the pip")
	}
	if me.ManaPool.CountColor("B") != 1 {
		t.Errorf("pool %v, want the {B} left", me.ManaPool)
	}
}
