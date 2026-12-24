package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combat_damage_limit_test.go — CardView.combat_damage_limit (#7610): the
// most combat damage one source can deal a creature under a standing
// prevention (CR 615.1a), read off the real catalog rows.

func TestCombatDamageLimitReadsTheStandingPreventions(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	limits := func() map[string]int {
		t.Helper()
		out := map[string]int{}
		v := protocol.ViewOfGameFor(g, opp.ID.String())
		for i := range v.Battlefield.Cards {
			if c := &v.Battlefield.Cards[i]; c.CombatDamageLimit != nil {
				out[c.InstanceID] = *c.CombatDamageLimit
			}
		}
		return out
	}
	want := func(step string, id uuid.UUID, n int) {
		t.Helper()
		got, ok := limits()[id.String()]
		if n < 0 && ok {
			t.Errorf("%s: limit %d, want none", step, got)
		}
		if n >= 0 && (!ok || got != n) {
			t.Errorf("%s: limit %d (sent %v), want %d", step, got, ok, n)
		}
	}

	raptor := effectstest.B16Creature(g, me.ID, "Raptor", "Creature — Dinosaur", 5, 5, "G")
	bear := effectstest.B16Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2, "G")
	theirs := effectstest.B16Creature(g, opp.ID, "Their Raptor", "Creature — Dinosaur", 5, 5, "G")
	want("no prevention", raptor, -1)

	altisaur := effectstest.B27Push(g, me.ID, "Temple Altisaur", "Creature — Dinosaur", cmdr2B08TempleOID, "{4}{W}", 3, 4, "W")
	want("another Dinosaur beside Temple Altisaur", raptor, 1)
	want("Temple Altisaur itself", altisaur, -1)
	want("a Bear beside it", bear, -1)
	want("an opponent's Dinosaur", theirs, -1)

	cho := effectstest.B27Push(g, me.ID, "Cho-Manno, Revolutionary", "Legendary Creature — Human Rebel", "91af5e35-b3b8-43ce-b1ea-997ed74e4ad2", "{2}{W}{W}", 2, 2, "W")
	want("Cho-Manno", cho, 0)
	// Uncle Istvan's prevention reads the source, and Mark of Asylum's
	// covers noncombat damage only.
	istvan := effectstest.B27Push(g, me.ID, "Uncle Istvan", "Creature — Human", "44e855a4-95f9-4515-a868-a8ad7a2db751", "{1}{B}{B}{B}", 1, 3, "B")
	want("Uncle Istvan", istvan, -1)
	effectstest.B27Push(g, me.ID, "Mark of Asylum", "Enchantment", "d4327e06-ee89-459c-a43a-dc064e198fef", "{1}{W}", 0, 0, "W")
	want("a Bear under Mark of Asylum", bear, -1)

	// CR 615.12: nothing is prevented, so nothing is limited.
	effectstest.B27Push(g, opp.ID, "Leyline of Punishment", "Enchantment", "2608df54-dfbe-417d-aef5-49afbdfb03da", "{2}{R}{R}", 0, 0, "R")
	want("under Leyline of Punishment", raptor, -1)
	want("Cho-Manno under Leyline of Punishment", cho, -1)
}

// The limit a "while it has a +1/+1 counter on it" prevention sends goes
// with the counters.
func TestCombatDamageLimitFollowsThePreventionsCondition(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.B27Push(g, me.ID, "Polukranos, Unchained", "Legendary Creature — Zombie Hydra", "649e7237-b38b-43e9-83f4-763751fb1bea", "{2}{B}{G}", 0, 0, "B", "G")
	limit := func() (int, bool) {
		var limits map[uuid.UUID]int
		g.WithWriteLock(func() { limits = g.CombatDamageLimitsForEffect() })
		n, ok := limits[id]
		return n, ok
	}
	if n, ok := limit(); ok {
		t.Errorf("no counters: limit %d, want none", n)
	}
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == id {
			g.Battlefield.Cards[i].Counters = map[string]int{game.CounterPlusOne: 6}
		}
	}
	if n, ok := limit(); !ok || n != 0 {
		t.Errorf("six counters: limit %d (%v), want 0", n, ok)
	}
}
