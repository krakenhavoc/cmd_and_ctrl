package teststo

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_myr_battlesphere_10321_test.go — #10321 (trig199's
// audit, 199200 T6; trig204's replay, 199004 T9–T12): Myr Battlesphere's
// attack trigger ("you may tap X untapped Myr you control. If you do, this
// creature gets +X/+0 until end of turn and deals X damage to the player
// or planeswalker it's attacking") was a closure, so the batch beside
// Pyreswipe Hawk's pump asked "The game can't yet compare Myr
// Battlesphere's trigger with the others". It now declares
// FootprintTapSubtypePumpAndHitAttacked.

const t206BattlesphereOracle = "c53ba31a-ba27-4e17-9a92-311acb1cab29"

// t206Table seats Myr Battlesphere and two untapped Myr tokens for seat 0,
// plus whatever setup adds, and returns the Battlesphere and the Myr.
func t206Table(t *testing.T, setup func(g *game.Game, me *game.Player)) (*game.Game, *game.Player, *game.Player, uuid.UUID, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	sphere := effectstest.B12Push(g, me.ID, "Myr Battlesphere", "Artifact Creature — Myr Construct", t206BattlesphereOracle, 4, 7)
	var myr []uuid.UUID
	for i := 0; i < 2; i++ {
		myr = append(myr, effectstest.B21Push(g, me.ID, "Myr", "Token Artifact Creature — Myr", "", 1, 1))
	}
	if setup != nil {
		setup(g, me)
	}
	return g, me, opp, sphere, myr
}

// t206Settle passes priority until the stack is empty, tapping every
// offered Myr at each Battlesphere prompt, and fails on any other prompt.
func t206Settle(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	for i := 0; i < 64; i++ {
		if c := effectstest.ChooseCardsChoiceFor(g, me.ID); c != nil {
			if err := g.ResolveChooseCards(c.ID, me.ID, c.ChooseCards); err != nil {
				t.Fatalf("ResolveChooseCards: %v", err)
			}
			continue
		}
		if len(g.PendingChoices) > 0 {
			t.Fatalf("a prompt opened: %+v", g.PendingChoices[0])
		}
		if effectstest.StackFullyEmpty(g) {
			return
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the stack never settled")
}

// The audit's batch: Myr Battlesphere attacks beside Pyreswipe Hawk. The
// Hawk's pump reads its controller's artifacts' mana values, which tapping
// a Myr doesn't change, and the pumps commute, so no order prompt. The
// Battlesphere taps both Myr, gets +2/+0 and deals 2 to the player it
// attacks.
func TestMyrBattlesphereBesidePyreswipeHawkDoesNotAsk10321(t *testing.T) {
	var hawk uuid.UUID
	g, me, opp, sphere, myr := t206Table(t, func(g *game.Game, me *game.Player) {
		hawk = effectstest.B12Push(g, me.ID, "Pyreswipe Hawk", "Creature — Elemental Bird", i9883HawkOracle, 4, 4)
	})
	life := opp.Life
	declareAt(t, g, map[uuid.UUID]uuid.UUID{sphere: opp.ID, hawk: opp.ID})
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("the Battlesphere beside the Hawk asked: %q", c.TriggerOrderWhy)
	}
	t206Settle(t, g, me)
	for _, id := range myr {
		if !effectstest.TappedOnBattlefield(t, g, id) {
			t.Error("a Myr wasn't tapped")
		}
	}
	if p := effectstest.EffectivePower(t, g, sphere); p != 6 {
		t.Errorf("the Battlesphere has power %d, want 6 (4 + 2 Myr)", p)
	}
	if opp.Life != life-2 {
		t.Errorf("the attacked player's life %d, want %d", opp.Life, life-2)
	}
}

// Two Battlespheres attacking pick among the same Myr: the first to resolve
// can tap them all, so the order shows and the batch still asks.
func TestTwoMyrBattlespheresStillAsk10321(t *testing.T) {
	var second uuid.UUID
	g, _, opp, sphere, _ := t206Table(t, func(g *game.Game, me *game.Player) {
		second = effectstest.B12Push(g, me.ID, "Myr Battlesphere", "Artifact Creature — Myr Construct", t206BattlesphereOracle, 4, 7)
	})
	declareAt(t, g, map[uuid.UUID]uuid.UUID{sphere: opp.ID, second: opp.ID})
	if c := effectstest.TriggerOrderPrompt(g); c == nil {
		t.Fatal("two Battlespheres sharing their Myr did not ask")
	}
}
