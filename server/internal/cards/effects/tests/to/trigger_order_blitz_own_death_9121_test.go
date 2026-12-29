package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_blitz_own_death_9121_test.go — #9121: a blitzed
// creature's own granted "When this creature dies, draw a card" watches
// its end-step sacrifice. The check reads that draw as one more item of
// the batch (inducedOwnDeathItemsLocked), so beside a trigger it commutes
// with the end step doesn't ask, and beside one that sees the death or
// reads the hand it still does.

// b9121HandProbe is a described hellbent "if you have no cards in hand,
// you gain 4 life" at the end step, so it shares the blitz sacrifice's
// batch and the draw can turn its "if".
const b9121HandProbe = "test-9121-end-step-hand-probe"

func init() {
	effects.Register(effects.Spec{
		OracleID: b9121HandProbe,
		Name:     "End-Step Hellbent Probe",
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfPlayers("you have no cards in hand",
				effects.PlayerReads{effects.HandAtMost(game.FootprintYou)}, func(g *game.Game, you uuid.UUID) bool {
					p := g.PlayerByIDForEffect(you)
					return p != nil && p.Hand.Size() == 0
				},
				effects.AtYourEndStep("End-Step Hellbent Probe — you gain 4 life", effects.Do(effects.GainLife{Amount: 4}))),
		},
	})
}

// blitzEndStep plays a blitzed Bear's end step beside the given board,
// in the default mode or, for "offered" and "reversed", always asking and
// answering in that order. It reports whether it asked and the game left.
func blitzEndStep(t *testing.T, board func(g *game.Game, me *game.Player), mode string) (bool, string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	board(g, me)
	blitzBear(t, g, me)
	if mode != "" {
		if err := g.SetTriggerOrderPreference(me.ID, game.TriggerOrderAlways); err != nil {
			t.Fatal(err)
		}
	}
	hand := len(me.Hand.Cards)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	asked := k8089Settle(t, g, me.ID, mode == "reversed")
	if n := len(effectstest.BattlefieldIDsNamed(g, "Bear")); n != 0 {
		t.Errorf("%s: %d Bears still on the battlefield", mode, n)
	}
	if got := len(me.Hand.Cards); got != hand+1 {
		t.Errorf("%s: hand %d, want %d (the blitz draw)", mode, got, hand+1)
	}
	return asked, k8089Final(g)
}

func statueBoard(g *game.Game, me *game.Player) {
	effectstest.PushCatalogPermanent(g, me.ID, "God-Pharaoh's Statue", "Legendary Artifact", godPharaohsStatueOracle, false)
}

// Beside God-Pharaoh's Statue's drain the sacrifice and the draw it sets
// off commute with the drain: no prompt, and both orders end the same.
func TestBlitzSacrificeBesideStatueDoesNotAsk(t *testing.T) {
	k8089Same(t, func(mode string) (bool, string) { return blitzEndStep(t, statueBoard, mode) })
}

// The drain still lands on each opponent, once.
func TestBlitzSacrificeBesideStatueDrainsAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	statueBoard(g, me)
	blitzBear(t, g, me)
	life, hand := opp.Life, len(me.Hand.Cards)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if opp.Life != life-1 {
		t.Errorf("opponent at %d, want %d", opp.Life, life-1)
	}
	if got := len(me.Hand.Cards); got != hand+1 {
		t.Errorf("hand %d, want %d", got, hand+1)
	}
}

// What can show keeps the prompt: Zulaport Cutthroat watches the death
// itself, and a described "if you have no cards in hand" with none in hand
// reads the hand the blitz draw adds to.
func TestBlitzOwnDeathDrawStillAsksWhereTheOrderShows(t *testing.T) {
	for _, c := range []struct {
		name  string
		why   string
		board func(g *game.Game, me *game.Player)
	}{
		{"Zulaport sees the death", "Zulaport Cutthroat watches permanents leaving the battlefield.", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
			statueBoard(g, me)
		}},
		{"a hand-size condition the draw can turn",
			"End-Step Hellbent Probe's trigger checks its \"if\" again as it resolves, and another of these triggers can change the answer.", func(g *game.Game, me *game.Player) {
				effectstest.PushCatalogPermanent(g, me.ID, "End-Step Hellbent Probe", "Artifact", b9121HandProbe, false)
				g.WithWriteLock(func() { me.Hand.Cards = nil })
			}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.AdvanceToMain(t, g)
			c.board(g, me)
			blitzBear(t, g, me)
			effectstest.AdvanceTo(t, g, game.StepEnd)
			ch := effectstest.SettleUntilOrderPrompt(t, g)
			if ch == nil {
				t.Fatal("no prompt, want one")
			}
			if ch.TriggerOrderWhy != c.why {
				t.Errorf("why = %q, want %q", ch.TriggerOrderWhy, c.why)
			}
		})
	}
}
