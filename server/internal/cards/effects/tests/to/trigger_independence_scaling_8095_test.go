package teststo

import (
	"github.com/google/uuid"

	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_scaling_8095_test.go — #8095: a replacement that
// only scales the amount of each event it applies to (Doubling Season's
// "twice that many", Hardened Scales' "plus one", Angel of Vitality's
// "that much life plus 1") was read as a reactor, so every batch that
// made a token, placed a counter or changed a life total asked "Doubling
// Season watches tokens being created" or "Angel of Vitality watches life
// totals".

const (
	doublingSeasonOracle   = "01546b7d-a233-4176-8843-d732074dc5b6"
	angelOfVitalityOracle  = "635fe908-6f58-4c9e-ac55-0775a7c6f278"
	hardenedScalesOracle   = "a1f3da21-af6d-450e-bf0b-985d158418e6"
	torbranOracle          = "8c3495bf-02e7-4ad9-949d-92eb3d2b662a"
	parallelLivesOracle    = "84dc94b2-95fb-4d53-aaa2-191cb645639f"
	youngPyromancerOracle8 = effectstest.B07YoungPyromancerOracle
)

func pushScaler(g *game.Game, controller uuid.UUID, oracle, name, typeLine string) {
	effectstest.PushCatalogPermanent(g, controller, name, typeLine, oracle, false)
}

func TestScalingReplacementIsNotAReactor(t *testing.T) {
	for _, c := range []struct {
		name string
		// endStep: the batch is the Statue's drain and a scheduled draw at
		// the end step; otherwise it is Young Pyromancer's Elemental and
		// Guttersnipe's damage on a cast.
		endStep bool
		setup   func(g *game.Game, me, opp *game.Player)
	}{
		{"Angel of Vitality beside the Statue's drain and a draw", true, func(g *game.Game, me, _ *game.Player) {
			pushScaler(g, me.ID, angelOfVitalityOracle, "Angel of Vitality", "Creature — Angel")
		}},
		{"an opponent's Angel of Vitality beside the Statue's drain and a draw", true, func(g *game.Game, _, opp *game.Player) {
			pushScaler(g, opp.ID, angelOfVitalityOracle, "Angel of Vitality", "Creature — Angel")
		}},
		{"Doubling Season beside Young Pyromancer's token and Guttersnipe's damage", false, func(g *game.Game, me, _ *game.Player) {
			pushScaler(g, me.ID, doublingSeasonOracle, "Doubling Season", "Enchantment")
		}},
		{"Parallel Lives and Hardened Scales beside Young Pyromancer's token and Guttersnipe's damage", false, func(g *game.Game, me, _ *game.Player) {
			pushScaler(g, me.ID, parallelLivesOracle, "Parallel Lives", "Enchantment")
			pushScaler(g, me.ID, hardenedScalesOracle, "Hardened Scales", "Enchantment")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			c.setup(g, me, opp)
			if c.endStep {
				pushStatueExileInstead(g, me.ID)
				scheduleAtEndStep(g, me.ID, "Urza's Bauble — draw a card", effects.DrawOneBody)
				effectstest.AdvanceTo(t, g, game.StepEnd)
			} else {
				effectstest.PushCatalogPermanent(g, me.ID, "Young Pyromancer", "Creature — Human Shaman", youngPyromancerOracle8, false)
				effectstest.PushCatalogPermanent(g, me.ID, "Guttersnipe", "Creature — Goblin Shaman", effectstest.B03GuttersnipeOracle, false)
				effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
			}
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Errorf("asked for an order: %q", ch.TriggerOrderWhy)
			}
		})
	}
}

// Doubling Season still doubles the Elemental, with no prompt in front.
func TestScalingReplacementStillScales(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	pushScaler(g, me.ID, doublingSeasonOracle, "Doubling Season", "Enchantment")
	effectstest.PushCatalogPermanent(g, me.ID, "Young Pyromancer", "Creature — Human Shaman", youngPyromancerOracle8, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Guttersnipe", "Creature — Goblin Shaman", effectstest.B03GuttersnipeOracle, false)
	effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if n := len(effectstest.BattlefieldIDsNamed(g, "Elemental")); n != 2 {
		t.Errorf("%d Elementals, want 2", n)
	}
}

// What can show keeps the prompt: Torbran adds to damage, which reaches
// the elimination rule, and is no scaling the declaration covers; and an
// item that changes Doubling Season itself (here Ugin's exile of a
// colored permanent) changes how the rest resolve.
func TestScalingReplacementStillAsksWhereTheOrderShows(t *testing.T) {
	for _, c := range []struct {
		name string
		run  func(t *testing.T, g *game.Game, me, opp *game.Player)
	}{
		{"Torbran beside two damage triggers", func(t *testing.T, g *game.Game, me, _ *game.Player) {
			pushScaler(g, me.ID, torbranOracle, "Torbran, Thane of Red Fell", "Legendary Creature — Dwarf Noble")
			pushDamageEachOpponentPair(g, me.ID)
			effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
		}},
		{"Ugin exiles the opponent's Doubling Season beside Vivi's damage", func(t *testing.T, g *game.Game, me, opp *game.Player) {
			pushColoredVivi(g, me.ID)
			effectstest.PushCatalogWalker(g, me.ID, "Ugin, Eye of the Storms", effectstest.UginEyeOfTheStormsOracle, 7)
			season := effectstest.PushUginVictim(g, opp.ID, "Doubling Season", []string{"G"})
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == season {
					g.Battlefield.Cards[i].OracleID = doublingSeasonOracle
				}
			}
			castColorlessSorcery(t, g)
			effectstest.B04WaitForPick(t, g, me.ID)
			effectstest.PickCard(t, g, me.ID, season)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			c.run(t, g, me, opp)
			ch := effectstest.SettleUntilOrderPrompt(t, g)
			if ch == nil {
				ch = effectstest.TriggerOrderPromptFor(g, me.ID)
			}
			if ch == nil {
				t.Fatal("no prompt, want one")
			}
			t.Logf("%q", ch.TriggerOrderWhy)
		})
	}
}
