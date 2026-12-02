package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d111_cards_test.go — Champions of Kamigawa, gap batch d111 (#5603).
// Each test plays the real catalog entry and asserts what its text says.

const (
	d111RespiteOracle = "8dbc1563-63b0-4a13-9fcc-bcd592015189"
	d111JuganOracle   = "6d138115-36bf-4cf8-8033-197cea2d0208"
	d111MessengerOID  = "a8ba7a21-b2fe-42fd-87dd-6611c3105096"
	d111BellOracle    = "2935b603-d459-4f50-b244-0746febaaacd"
	d111MothOracle    = "537a255c-a77b-4691-9461-68efb1aba7d4"
	d111FiresRoarOID  = "c247382f-821e-4f3c-9d34-450794ce74c3"
	d111OldStoneOID   = "575d08b2-3150-47d2-8f83-e8bb1f184c0f"
	d111TwistedOracle = "f23bc7a3-325b-4b37-a4d8-19f3b260ca3d"
	d111PaintedOracle = "1335c655-35f5-4561-8e12-d79124e52ce6"
	d111WaningMoonOID = "c42e3df9-b9e1-4b36-bc9d-05351f87d707"
)

func TestD111EveryCardIsRegisteredFull(t *testing.T) {
	for id, name := range map[string]string{
		d111RespiteOracle: "Joyous Respite", d111JuganOracle: "Jugan, the Rising Star", d111MessengerOID: "Jukai Messenger",
		d111BellOracle: "Junkyo Bell", d111MothOracle: "Kabuto Moth", d111FiresRoarOID: "Kami of Fire's Roar",
		d111OldStoneOID: "Kami of Old Stone", d111TwistedOracle: "Kami of Twisted Reflection",
		d111PaintedOracle: "Kami of the Painted Road", d111WaningMoonOID: "Kami of the Waning Moon",
	} {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s registration: %+v", name, spec)
		}
	}
}

func TestD111PrintedKeywords(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, oracle string
		keywords               []string
	}{
		{"Jugan, the Rising Star", "Legendary Creature — Dragon Spirit", d111JuganOracle, []string{"flying"}},
		{"Jukai Messenger", "Creature — Human Monk", d111MessengerOID, []string{"forestwalk"}},
		{"Kabuto Moth", "Creature — Spirit", d111MothOracle, []string{"flying"}},
		{"Kami of the Waning Moon", "Creature — Spirit", d111WaningMoonOID, []string{"flying"}},
	} {
		g := effectstest.NewCatalogGame(t)
		id := effectstest.B12Push(g, g.Seats[0].ID, tc.name, tc.typeLine, tc.oracle, 1, 1)
		for _, kw := range tc.keywords {
			if !effectstest.HasKeywordOnBattlefield(t, g, id, kw) {
				t.Errorf("%s lacks %s", tc.name, kw)
			}
		}
	}
}

func TestD111KamiOfOldStoneIsAOneSeven(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.B12Push(g, g.Seats[0].ID, "Kami of Old Stone", "Creature — Spirit", d111OldStoneOID, 1, 7)
	if p, tough := effectstest.EffectivePTOf(t, g, id); p != 1 || tough != 7 {
		t.Errorf("Kami of Old Stone is %d/%d, want 1/7", p, tough)
	}
}

func TestD111JoyousRespiteGainsLifePerLandYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for i := 0; i < 3; i++ {
		effectstest.B12Push(g, me.ID, "Forest", "Basic Land — Forest", "", 0, 0)
	}
	effectstest.B12Push(g, opp.ID, "Their Island", "Basic Land — Island", "", 0, 0)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CCCG")
	id := effectstest.HandCardOf(g, me, "Joyous Respite", "Sorcery — Arcane", "{3}{G}", d111RespiteOracle)
	life := me.Life
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 {
		t.Errorf("life %d → %d, want +3 (one per land I control)", life, me.Life)
	}
}

func TestD111CastTriggersTargetACreature(t *testing.T) {
	for _, tc := range []struct {
		name, oracle string
		check        func(t *testing.T, g *game.Game, target uuid.UUID)
	}{
		{"Kami of the Waning Moon", d111WaningMoonOID, func(t *testing.T, g *game.Game, target uuid.UUID) {
			if !effectstest.HasKeywordOnBattlefield(t, g, target, "fear") {
				t.Error("the target did not gain fear")
			}
		}},
		{"Kami of Fire's Roar", d111FiresRoarOID, func(t *testing.T, g *game.Game, target uuid.UUID) {
			effectstest.AssertRestrictions(t, g, target, game.CantBlock)
		}},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.B12Push(g, me.ID, tc.name, "Creature — Spirit", tc.oracle, 2, 2)
		bear := effectstest.B12Creature(g, g.Seats[1].ID, "Bear", "Creature — Bear", 2, 2)
		effectstest.CastCatalogSpell(t, g, "Plain Bear", "Creature — Bear", "", nil)
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.HasKeywordOnBattlefield(t, g, bear, "fear") {
			t.Fatalf("%s: a Bear spell triggered it", tc.name)
		}
		effectstest.CastCatalogSpell(t, g, "An Arcane Spell", "Instant — Arcane", "", nil)
		effectstest.AnswerPickTarget(t, g, bear)
		effectstest.PassPriorityAroundTable(t, g)
		tc.check(t, g, bear)
	}
}

func TestD111KamiOfThePaintedRoadGainsProtectionFromAColorOfYourChoice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	kami := effectstest.B12Push(g, me.ID, "Kami of the Painted Road", "Creature — Spirit", d111PaintedOracle, 3, 3)
	effectstest.CastCatalogSpell(t, g, "An Arcane Spell", "Instant — Arcane", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerColor(t, g, me.ID, "R")
	if !effectstest.HasKeywordOnBattlefield(t, g, kami, "protection from red") {
		t.Error("the Kami did not gain protection from red")
	}
	effectstest.DcCleanup(g)
	if effectstest.HasKeywordOnBattlefield(t, g, kami, "protection from red") {
		t.Error("the protection outlived the turn")
	}
}

func TestD111KamiOfTwistedReflectionBouncesAnotherCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	kami := effectstest.B12Push(g, me.ID, "Kami of Twisted Reflection", "Creature — Spirit", d111TwistedOracle, 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, g.Seats[1].ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.ActivateOn(t, g, me.ID, kami, 0, theirs); err == nil {
		t.Fatal("a creature I do not control was a legal target")
	}
	if err := effectstest.ActivateOn(t, g, me.ID, kami, 0, bear); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(kami) {
		t.Error("the Kami was not sacrificed")
	}
	if !me.Hand.Contains(bear) {
		t.Error("the Bear did not return to my hand")
	}
}

func TestD111KabutoMothPumpsATargetCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	moth := effectstest.B12Push(g, me.ID, "Kabuto Moth", "Creature — Spirit", d111MothOracle, 1, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.ActivateOn(t, g, me.ID, moth, 0, bear); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 3 || tough != 4 {
		t.Errorf("the Bear is %d/%d, want 3/4", p, tough)
	}
	if !effectstest.TappedForTest(t, g, moth) {
		t.Error("the {T} cost did not tap the Moth")
	}
	effectstest.DcCleanup(g)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 2 || tough != 2 {
		t.Errorf("the bonus outlived the turn (%d/%d)", p, tough)
	}
}

func TestD111JuganDistributesFiveCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	jugan := effectstest.B12Push(g, me.ID, "Jugan, the Rising Star", "Legendary Creature — Dragon Spirit", d111JuganOracle, 5, 5)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	elk := effectstest.B12Creature(g, opp.ID, "Elk", "Creature — Elk", 3, 3)
	effectstest.KillCreature(t, g, me.ID, jugan)
	effectstest.B17PickCardsDivided(t, g, me.ID, map[uuid.UUID]int{bear: 3, elk: 2}, bear, elk)
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.ConfirmForTriggerPrompt(g, me.ID)
	if prompt == nil {
		t.Fatalf("no \"you may\" prompt: %+v", g.PendingChoices)
	}
	if err := g.ResolveTriggerPrompt(prompt.ID, me.ID, true); err != nil {
		t.Fatalf("ResolveTriggerPrompt: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, bear, game.CounterPlusOne); got != 3 {
		t.Errorf("the Bear has %d counters, want 3", got)
	}
	if got := effectstest.CounterCount(g, elk, game.CounterPlusOne); got != 2 {
		t.Errorf("the Elk has %d counters, want 2", got)
	}
}

func TestD111JugansCountersCanBeDeclined(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	jugan := effectstest.B12Push(g, me.ID, "Jugan, the Rising Star", "Legendary Creature — Dragon Spirit", d111JuganOracle, 5, 5)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.KillCreature(t, g, me.ID, jugan)
	effectstest.B17PickCardsDivided(t, g, me.ID, map[uuid.UUID]int{bear: 5}, bear)
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.ConfirmForTriggerPrompt(g, me.ID)
	if prompt == nil {
		t.Fatal("no prompt")
	}
	if err := g.ResolveTriggerPrompt(prompt.ID, me.ID, false); err != nil {
		t.Fatalf("decline: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, bear, game.CounterPlusOne); got != 0 {
		t.Errorf("the Bear has %d counters after declining", got)
	}
}

func TestD111JunkyoBellPumpsByCreaturesYouControlThenSacrifices(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Junkyo Bell", "Artifact", d111BellOracle, 0, 0)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, me.ID, "Elk", "Creature — Elk", 3, 3)
	effectstest.B12Creature(g, g.Seats[1].ID, "Their Elk", "Creature — Elk", 3, 3)
	effectstest.WalkToUpkeepOfSeat0(t, g)
	effectstest.AnswerTriggerTargets(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.ConfirmForTriggerPrompt(g, me.ID)
	if prompt == nil {
		t.Fatalf("no \"you may\" prompt: %+v", g.PendingChoices)
	}
	if err := g.ResolveTriggerPrompt(prompt.ID, me.ID, true); err != nil {
		t.Fatalf("ResolveTriggerPrompt: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 4 || tough != 4 {
		t.Fatalf("the Bear is %d/%d, want 4/4 (+2/+2: two creatures I control)", p, tough)
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(bear) {
		t.Error("the Bear was not sacrificed at the next end step")
	}
}

func TestD111JunkyoBellDeclinedDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Junkyo Bell", "Artifact", d111BellOracle, 0, 0)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.WalkToUpkeepOfSeat0(t, g)
	effectstest.AnswerTriggerTargets(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.ConfirmForTriggerPrompt(g, me.ID)
	if prompt == nil {
		t.Fatal("no prompt")
	}
	if err := g.ResolveTriggerPrompt(prompt.ID, me.ID, false); err != nil {
		t.Fatalf("decline: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 2 {
		t.Errorf("the Bear's power is %d after declining", p)
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Error("the Bear was sacrificed although the Bell was declined")
	}
}
