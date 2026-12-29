package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_graveyard_moves_8403_test.go — #8403: a token
// being created emits a zone move, and Syr Konrad's and Turntimber
// Sower's rows watch zone moves, so every token batch beside them asked
// "Syr Konrad watches cards changing zones". They see only cards put into
// a graveyard or leaving one (GraveyardWatch.GraveyardMovesOnly).

const (
	t65SyrKonradOracle  = "14c3ff84-1e82-4606-a433-869fc52cc382"
	t65TurntimberOracle = "23d7d8ba-5237-4ffc-bd5f-b07ff9ec73af"
)

// Each row that declares GraveyardMovesOnly is held to its filter by
// TestGraveyardMovesOnlyRowsMatchNoMoveOutsideAGraveyard (#9874), which
// probes more moves and more cards than this file's first probe did.

// An instant under Young Pyromancer and Guttersnipe makes an Elemental
// and deals 2 to each opponent: beside Syr Konrad or Turntimber Sower,
// neither of which sees a token come into the game, no prompt.
func TestGraveyardMoveWatchersDoNotAskBesideATokenBatch(t *testing.T) {
	for _, w := range []struct{ name, typeLine, oracle string }{
		{"Syr Konrad, the Grim", "Legendary Creature — Human Knight", t65SyrKonradOracle},
		{"Turntimber Sower", "Creature — Elf Druid", t65TurntimberOracle},
	} {
		t.Run(w.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			effectstest.PushCatalogPermanent(g, me.ID, w.name, w.typeLine, w.oracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Young Pyromancer", "Creature — Human Shaman", youngPyromancerOracle8, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Guttersnipe", "Creature — Goblin Shaman", effectstest.B03GuttersnipeOracle, false)
			oppLife := opp.Life
			effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("Young Pyromancer and Guttersnipe beside %s asked: %q", w.name, ch.TriggerOrderWhy)
			}
			effectstest.SettleWithoutPrompts(t, g)
			if n := len(effectstest.BattlefieldIDsNamed(g, "Elemental")); n != 1 {
				t.Errorf("%d Elementals, want 1", n)
			}
			if opp.Life != oppLife-2 {
				t.Errorf("opponent's life %d → %d, want -2", oppLife, opp.Life)
			}
		})
	}
}

// A mill beside the token can put a card into the graveyard, which Syr
// Konrad sees: the prompt stays.
func TestSyrKonradStillAsksBesideAMill(t *testing.T) {
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: millOnNoncreature8156, Name: "Noncreature Mill Probe",
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.B10NoncreatureSpellCastByYou, "Noncreature Mill Probe — mill a card",
				effects.Do(effects.MillCards{N: 1})),
		},
	})
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 3; i++ {
		effectstest.B02TopOfLibrary(me, "Library Card", "Creature — Bear")
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Syr Konrad, the Grim", "Legendary Creature — Human Knight", t65SyrKonradOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Young Pyromancer", "Creature — Human Shaman", youngPyromancerOracle8, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Noncreature Mill Probe", "Enchantment", millOnNoncreature8156, false)
	effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("a mill beside Young Pyromancer under Syr Konrad did not ask")
	}
}
