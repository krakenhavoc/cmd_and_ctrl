package teststo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_speed_8545_test.go — #8545's last two batches:
// Old Gnawbone's Treasures beside the speed trigger's increase, and
// Ghirapur Grand Prix's "X +1/+1 counters, where X is your speed" beside
// the monarch's draw. Speed now has a write (the increase) and a read
// (Grand Prix's counters), so neither batch asks, while a read beside a
// write of the same speed still does.

const t111SamutOracle = "ee89c719-5ae8-4316-bfd0-cfe3684b5859"

var t111GrandPrix = effectstest.PlaneFixture{Oracle: "6515e8d6-26ff-4716-a62d-a5847d0933e7", Name: "Ghirapur Grand Prix", TypeLine: "Plane — Avishkar"}

func TestGhirapurGrandPrixCountersDeclareASpeedRead(t *testing.T) {
	for _, row := range game.CatalogTriggers(t111GrandPrix.Oracle) {
		if len(row.Footprint) == 0 || row.Footprint[0].Kind != game.FootprintCounterOnTargets {
			continue
		}
		if len(row.Footprint) != 1 || row.Footprint[0].Kind != game.FootprintCounterOnTargets || !row.Footprint[0].AmountFromSpeed {
			t.Errorf("the end-step row declares %+v, want +1/+1 counters counted off the speed", row.Footprint)
		}
		return
	}
	t.Fatal("no row of Ghirapur Grand Prix declares its end-step counters")
}

// gnawboneHitsWithSpeed is the issue's 11400903 t6–t8: on my turn, with
// speed, a creature of mine hits an opponent beside Old Gnawbone, so
// Gnawbone's Treasures and the speed trigger fire together.
func gnawboneHitsWithSpeed(t *testing.T, extra ...[3]string) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Old Gnawbone", "Legendary Creature — Dragon", oldGnawboneOracle, false)
	for _, o := range extra {
		effectstest.PushCatalogPermanent(g, me.ID, o[0], o[1], o[2], false)
	}
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	g.SetSpeedForTest(me.ID, 1)
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 3)
	return g, me
}

func TestOldGnawboneBesideTheSpeedIncreaseDoesNotAsk(t *testing.T) {
	g, me := gnawboneHitsWithSpeed(t)
	treasures := treasuresOf(g, me.ID)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := treasuresOf(g, me.ID) - treasures; got != 3 {
		t.Errorf("%d Treasures, want 3", got)
	}
	if got := g.SpeedOf(me.ID); got != 2 {
		t.Errorf("speed %d, want 2", got)
	}
}

// Samut gives my other creatures +X/+0 off my speed: a static that reads
// it, so the increase is left undescribed and the batch asks.
func TestTheSpeedIncreaseBesideASpeedReaderAsks(t *testing.T) {
	g, _ := gnawboneHitsWithSpeed(t, [3]string{"Samut, the Driving Force", "Legendary Creature — Human Warrior Cleric", t111SamutOracle})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("a permanent that reads speed must keep the prompt")
	}
}

// The issue's 11400903 t6–t7: Ghirapur Grand Prix's counters beside the
// monarch's end-step draw. The draw doesn't change a speed.
func TestGhirapurGrandPrixBesideTheMonarchsDrawDoesNotAsk(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, t111GrandPrix)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	g.SetSpeedForTest(me.ID, 2)
	g.Monarch = me.ID
	hand := me.Hand.Size()
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.AnswerPickTargetIfOpen(t, g, bear)
	if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetIfOpen(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterOnBattlefieldCard(g, bear, game.CounterPlusOne); got != 2 {
		t.Errorf("%d +1/+1 counters, want 2 (the speed)", got)
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d → %d, want the monarch's card", hand, me.Hand.Size())
	}
}

// The speed write is refused beside a permanent with "Start your engines!"
// or a max speed ability, on the grounds that every card whose abilities
// read a speed has one of the two. Planes are the exception: a plane is
// never on the battlefield, and Ghirapur Grand Prix's read is a declared
// step. This holds the catalog to that.
func TestSpeedReadersStartEnginesOrHaveMaxSpeed(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "cards", "*", "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no card files: %v", err)
	}
	readers := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src := string(b)
		if !strings.Contains(src, "YourSpeed(") && !strings.Contains(src, "SpeedOf(") && !strings.Contains(src, "HasMaxSpeed(") && !strings.Contains(src, "HighestSpeedPlayersForEffect(") {
			continue
		}
		readers++
		if strings.Contains(src, "StartYourEngines") || strings.Contains(src, "effects.MaxSpeed") || strings.Contains(src, "Plane —") {
			continue
		}
		t.Errorf("%s reads a speed but neither starts its engines nor has a max speed ability: speed_footprint.go's refusal won't see it", f)
	}
	if readers == 0 {
		t.Fatal("found no card that reads a speed: the scan is broken")
	}
	_ = effects.YourSpeed
}
