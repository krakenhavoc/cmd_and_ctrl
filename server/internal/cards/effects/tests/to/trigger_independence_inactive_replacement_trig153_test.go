package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_inactive_replacement_trig153_test.go — #10026
// (trig150): the trigger-order check's reactor scan read every replacement
// of a permanent by its Watches, so an unsolved Case's "Solved — if one or
// more tokens would be created under your control, those tokens plus a
// Clue token are created instead" asked beside a Treasure, though the
// replacement doesn't exist until the Case is solved (CR 719.3, ADR 0071).
// The probe is Case of the Pilfered Proof's solved line and to-solve row
// without its Detective entry trigger, which is #10025's.

const (
	caseProbeTrig153     = "test-trig153-case-probe"
	endTreasureTrig153   = "test-trig153-end-treasure"
	caseProbeWhyTrig153  = "Case Probe watches tokens being created."
	caseProbeNameTrig153 = "Case Probe"
)

func registerCaseProbeTrig153(t *testing.T) {
	t.Helper()
	effectstest.RegisterForTest(t, effects.Spec{OracleID: caseProbeTrig153, Name: caseProbeNameTrig153,
		Triggered: []game.TriggeredAbility{
			effects.ToSolve("Case Probe — to solve: you control a creature", func(g *game.Game, controller, _ uuid.UUID) bool {
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.Controller == controller && c.IsCreature() {
						return true
					}
				}
				return false
			}),
		},
		Replacements: []game.ReplacementEffect{{
			ActiveWhen: effects.Solved(),
			Watches:    []game.EventKind{game.EventTokenCreated},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return ev.Kind == game.RepEventCreateTokens && ev.TokenCount() > 0 && ev.TokenController == src.Controller
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.AddTokens(effects.RuleDefinedToken(effects.ClueToken()), 1)
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
			Label:      "Case Probe: plus a Clue",
		}},
	})
	effectstest.RegisterForTest(t, effects.Spec{OracleID: endTreasureTrig153, Name: "End Treasurer", Triggered: []game.TriggeredAbility{
		effects.AtYourEndStep("End Treasurer — create a Treasure token", effects.Do(effects.CreateTokenAdvanced{Spec: effects.Token(effects.TreasureToken()), N: 1})),
	}})
}

func orderPromptsCaseTrig153(g *game.Game) {
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
}

// caseBoardTrig153 is the issue's board: the probe Case, Zulaport Cutthroat
// and Pitiless Plunderer under me, with the Case solved or not. A Bear of
// mine dies, so the drain and the Treasure trigger together.
func caseBoardTrig153(t *testing.T, solved bool) (*game.Game, *game.Player, *game.PendingChoice) {
	t.Helper()
	registerCaseProbeTrig153(t)
	g := effectstest.NewCatalogGame(t)
	orderPromptsCaseTrig153(g)
	me := g.Seats[g.Turn.ActiveSeat]
	kase := effectstest.PushCatalogPermanent(g, me.ID, caseProbeNameTrig153, "Enchantment — Case", caseProbeTrig153, false)
	if solved {
		g.WithWriteLock(func() {
			if err := g.SolveCaseForEffect(kase); err != nil {
				t.Fatal(err)
			}
		})
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.OracleByName("Zulaport Cutthroat"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.OracleByName("Pitiless Plunderer"), false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bear); err != nil {
			t.Fatal(err)
		}
	})
	return g, me, effectstest.SettleUntilOrderPrompt(t, g)
}

func cluesOfTrig153(g *game.Game, p uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p && c.Name == "Clue" {
			n++
		}
	}
	return n
}

// On develop this asked "Case Probe watches tokens being created."
func TestAnUnsolvedCaseBesideATreasureAndADrainDoesNotAsk(t *testing.T) {
	g, me, ch := caseBoardTrig153(t, false)
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if n := cluesOfTrig153(g, me.ID); n != 0 {
		t.Errorf("%d Clues from an unsolved Case, want 0", n)
	}
}

func TestASolvedCaseBesideATreasureAndADrainStillAsks(t *testing.T) {
	_, _, ch := caseBoardTrig153(t, true)
	if ch == nil {
		t.Fatal("a solved Case beside a Treasure did not ask")
	}
	if ch.TriggerOrderWhy != caseProbeWhyTrig153 {
		t.Errorf("why %q, want %q", ch.TriggerOrderWhy, caseProbeWhyTrig153)
	}
}

// At my end step the Case's own to-solve trigger is in the batch beside a
// Treasure maker: if it resolves first the Treasure comes with a Clue, so
// the order shows.
func TestACaseSolvingInTheBatchStillAsks(t *testing.T) {
	registerCaseProbeTrig153(t)
	g := effectstest.NewCatalogGame(t)
	orderPromptsCaseTrig153(g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, caseProbeNameTrig153, "Enchantment — Case", caseProbeTrig153, false)
	effectstest.PushCatalogPermanent(g, me.ID, "End Treasurer", "Enchantment", endTreasureTrig153, false)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("a Case's to-solve trigger beside a Treasure maker did not ask")
	}
}
