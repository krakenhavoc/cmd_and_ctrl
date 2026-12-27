package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 122.5: moving a counter takes it off one object and puts it on another,
// and if either can't be done neither is. Under Solemnity nothing moves.

func cmsBoard(t *testing.T, name, typeLine, oracle string) (g *game.Game, from, to uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.SeedPermanentWithOracle(g, me.ID, "Solemnity", "Enchantment", "f0b4331b-ddd3-4f11-ba16-67c651c8954c")
	push := func(name, typeLine, oracle string, counters map[string]int) uuid.UUID {
		return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle, Power: 2, Toughness: 2,
			Owner: me.ID, Controller: me.ID, Counters: counters,
		})
	}
	from = push(name, typeLine, oracle, map[string]int{game.CounterPlusOne: 3})
	to = push("Bear", "Creature — Bear", "", nil)
	return g, from, to
}

func cmsKept(t *testing.T, g *game.Game, from, to uuid.UUID) {
	t.Helper()
	if n := effectstest.CountersOn(g, from, game.CounterPlusOne); n != 3 {
		t.Errorf("%d counters left on the first permanent, want all 3", n)
	}
	if n := effectstest.CountersOn(g, to, game.CounterPlusOne); n != 0 {
		t.Errorf("%d counters on the Bear, want 0", n)
	}
}

func TestOzolithKeepsItsCountersUnderSolemnity(t *testing.T) {
	g, oz, bear := cmsBoard(t, "The Ozolith", "Legendary Artifact", effectstest.OzolithOracle)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickCard(t, g, me.ID, bear)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	cmsKept(t, g, oz, bear)
}

func TestFateTransferMovesNothingUnderSolemnity(t *testing.T) {
	g, from, bear := cmsBoard(t, "Bear With Counters", "Creature — Bear", "")
	effectstest.CastCatalogSpell(t, g, "Fate Transfer", "Instant", "7a07451f-70b3-4bfd-af54-6b4182369652",
		[]game.TargetRef{{Kind: game.TargetCard, ID: from}, {Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	cmsKept(t, g, from, bear)
}

func TestForgottenAncientKeepsItsCountersUnderSolemnity(t *testing.T) {
	g, ancient, bear := cmsBoard(t, "Forgotten Ancient", "Creature — Elemental", effectstest.TdForgottenAncientOracle)
	me := g.Seats[0]
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range append([]*game.PendingChoice(nil), g.PendingChoices...) {
		switch c.Kind {
		case game.PendingChoiceOwnPermanents:
			if err := g.ResolveOwnPermanents(c.ID, me.ID, []uuid.UUID{bear}); err != nil {
				t.Fatalf("ResolveOwnPermanents: %v", err)
			}
		case game.PendingChoiceTheirPermanents:
			if err := g.ResolveTheirPermanents(c.ID, me.ID, nil); err != nil {
				t.Fatalf("ResolveTheirPermanents: %v", err)
			}
		}
	}
	effectstest.AnswerNumber(t, g, me.ID, 2)
	cmsKept(t, g, ancient, bear)
}

func TestAetherbornMarauderMovesNothingUnderSolemnity(t *testing.T) {
	g, from, _ := cmsBoard(t, "Bear With Counters", "Creature — Bear", "")
	me := g.Seats[0]
	marauder := effectstest.Cmdr2B23Cast(t, g, "Aetherborn Marauder", "Creature — Aetherborn Rogue", cmdr2AetherbornOracle, 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PayAmountPrompt(g, me.ID) != nil {
		effectstest.AnswerNumber(t, g, me.ID, 2)
	}
	cmsKept(t, g, from, marauder)
}
