package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_octomancer_8498_test.go — #8498 item 2: at the end
// step, Octomancer's "create a token that's a copy of target creature
// token that entered the battlefield this turn" beside Murmuration's
// Storm Crows and the monarch's draw asked every turn (data108, 10810300
// r9 and r13). The target is chosen as the trigger is put on the stack
// (CR 603.3d), so a Crow made later in the batch can't become it.

const t147OctomancerOracle = "1cf7e5a0-cc8f-4bf7-9767-2f3bcae26339"

// t147OctomancerTable is t72EndStepTable with Octomancer and Murmuration,
// two spells cast, and a 1/1 Saproling of mine that entered this turn.
func t147OctomancerTable(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g, me := t72EndStepTableWith(t, 2, func(g *game.Game, me *game.Player) {
		if err := g.CreateTokenForEffect(me.ID, effects.TokenCard("1/1 green Saproling"), 1); err != nil {
			t.Fatalf("the Saproling: %v", err)
		}
	}, [3]string{"Murmuration", "Enchantment", t72MurmurationOracle},
		[3]string{"Octomancer", "Creature — Frog Druid", t147OctomancerOracle})
	return g, me
}

func TestOctomancerBesideMurmurationAndTheMonarchDoesNotAsk(t *testing.T) {
	g, me := t147OctomancerTable(t)
	if effectstest.OpenPickTarget(g) {
		effectstest.AnswerFirstPickTarget(t, g)
	}
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if n := effectstest.TokensNamedControlledBy(g, "Saproling", me.ID); n != 2 {
		t.Errorf("%d Saprolings, want the first and Octomancer's copy", n)
	}
	if n := effectstest.TokensNamedControlledBy(g, "Storm Crow", me.ID); n != 2 {
		t.Errorf("%d Storm Crows, want Murmuration's 2", n)
	}
}

// The copy's entry is still read: Soul Warden watches it enter.
func TestOctomancerBesideSoulWardenStillAsks(t *testing.T) {
	g, _ := t72EndStepTableWith(t, 2, func(g *game.Game, me *game.Player) {
		if err := g.CreateTokenForEffect(me.ID, effects.TokenCard("1/1 green Saproling"), 1); err != nil {
			t.Fatalf("the Saproling: %v", err)
		}
	}, [3]string{"Octomancer", "Creature — Frog Druid", t147OctomancerOracle},
		[3]string{"Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle})
	if effectstest.OpenPickTarget(g) {
		effectstest.AnswerFirstPickTarget(t, g)
	}
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("no prompt: Soul Warden watches the copy enter")
	}
}
