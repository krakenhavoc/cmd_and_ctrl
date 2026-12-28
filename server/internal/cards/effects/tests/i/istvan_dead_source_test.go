package testsi

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Istvan's "prevent all damage that would be dealt to Istvan by creatures"
// covers a creature that is no longer there: a Devil token that died deals its
// 1 damage after it has ceased to exist, and it was a creature (CR 608.2h).
func TestIstvanPreventsDamageFromACreatureTokenThatDied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	name := "Istvan, Butcher of Eln"
	istvan := effectstest.PushSizedCreatureForTest(g, opp.ID, name, "Legendary Creature — Vampire Noble", "{2}{B}", []string{"B"}, 3, 9)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, istvan).OracleID = effectstest.OracleByName(name) })
	devil := effectstest.PushToken(g, me.ID, effects.DevilToken())
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(devil); err != nil {
			t.Fatal(err)
		}
	})
	c := effectstest.PassUntilPickTarget(t, g, me.ID)
	if c == nil {
		t.Fatal("the Devil's dies trigger asked for no target")
	}
	if err := g.ResolvePickTarget(c.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: istvan}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, istvan); got != 0 {
		t.Errorf("Istvan has %d damage from a creature, want 0", got)
	}
}
