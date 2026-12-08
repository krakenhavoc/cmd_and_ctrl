package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_happy_test.go — S82 seam S10-18 (#6479), owner answer Q27 (a):
// Trigger Happy makes a triggered ability of the target permanent trigger
// with no event objects, under the caster's control.

const triggerHappyOracle = "6190985c-7ec4-4313-8da5-5e46bfd7f3f7"

func castTriggerHappy(t *testing.T, g *game.Game, target game.TargetRef) {
	t.Helper()
	effectstest.Acrb1AddMana(t, g, g.Seats[g.Turn.ActiveSeat].ID, "{R}{R}")
	effectstest.CastCatalogSpell(t, g, "Trigger Happy", "Instant", triggerHappyOracle, []game.TargetRef{target})
}

// An opponent's Elvish Visionary's one triggered ability triggers for the
// caster: the caster draws, its controller does not, and nothing is asked.
func TestTriggerHappyTriggersTheOnlyAbilityUnderYourControl(t *testing.T) {
	spec, ok := effects.Lookup(triggerHappyOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || !spec.CaveatIsReading || len(spec.Caveats) != 1 {
		t.Fatalf("spec: %+v", spec)
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.StockLibraryFor(g, me, 5)
	effectstest.StockLibraryFor(g, opp, 5)
	elf := effectstest.PushCatalogPermanent(g, opp.ID, "Elvish Visionary", "Creature — Elf Shaman", "c6a3a882-a127-4590-93d7-679ef4313efe", false)
	mine, theirs := me.Hand.Size(), opp.Hand.Size()
	castTriggerHappy(t, g, game.TargetRef{Kind: game.TargetCard, ID: elf})
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestOptionPickFor(g, me.ID); p != nil {
		t.Fatalf("one triggered ability was asked about: %+v", p)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - mine; got != 1 {
		t.Errorf("the caster drew %d, want 1", got)
	}
	if opp.Hand.Size() != theirs {
		t.Errorf("the Visionary's controller drew %d, want 0", opp.Hand.Size()-theirs)
	}
}

// With two triggered abilities the caster chooses: Thragtusk's
// leaves-the-battlefield ability makes the Beast for the caster while
// Thragtusk stays.
func TestTriggerHappyAsksWhichAbilityTriggers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	tusk := effectstest.PushCatalogPermanent(g, opp.ID, "Thragtusk", "Creature — Beast", "0dd0e91a-d16b-4718-8d11-1a3fcf8e0753", false)
	life, theirLife := me.Life, opp.Life
	castTriggerHappy(t, g, game.TargetRef{Kind: game.TargetCard, ID: tusk})
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestOptionPickFor(g, me.ID)
	if p == nil {
		t.Fatal("the caster was not asked which ability triggers")
	}
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	beasts := 0
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Beast" {
			if c.Controller != me.ID {
				t.Errorf("the Beast is controlled by %v, want the caster", c.Controller)
			}
			beasts++
		}
	}
	if beasts != 1 || !g.Battlefield.Contains(tusk) {
		t.Errorf("beasts %d, Thragtusk on the battlefield %v; want one Beast and Thragtusk staying", beasts, g.Battlefield.Contains(tusk))
	}
	if me.Life != life || opp.Life != theirLife {
		t.Errorf("life changed: %d → %d, %d → %d", life, me.Life, theirLife, opp.Life)
	}
}

// "That much" refers to nothing and counts as 0: Sanguine Bond's ability
// triggers for the caster, who chooses its target opponent, and nobody loses
// life. A permanent with no triggered ability gives nothing to choose.
func TestTriggerHappyThatMuchIsZero(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bond := effectstest.PushCatalogPermanent(g, opp.ID, "Sanguine Bond", "Enchantment", "73089a39-a2f6-4aa2-a058-e6551475153d", false)
	before := map[string]int{}
	for _, p := range g.Seats {
		before[p.ID.String()] = p.Life
	}
	castTriggerHappy(t, g, game.TargetRef{Kind: game.TargetCard, ID: bond})
	effectstest.PassPriorityAroundTable(t, g)
	if pick := effectstest.PassUntilPickTarget(t, g, me.ID); pick == nil {
		t.Fatalf("the caster was not asked for the ability's target opponent: %+v", g.PendingChoices)
	}
	effectstest.PickTargetRefs(t, g, me.ID, nil, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if p.Life != before[p.ID.String()] {
			t.Errorf("seat %v life %d → %d, want no change", p.ID, before[p.ID.String()], p.Life)
		}
	}
}
