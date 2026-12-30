package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_closures_trig196_8724_test.go — three more rows of
// #8724 that were closures over a step that already declares a footprint,
// so each asked "The game can't yet compare X's trigger with the others"
// beside every partner: Bronzebeak Moa's "+3/+3 until end of turn"
// (ThisGetsUntilEOT), Spitfire Lagac's "1 damage to each opponent"
// (DamageEachOpponent) and Guul Draz Overseer's "other creatures you
// control get +1/+0, +2/+0 if that land is a Swamp" (IfElse over
// EnteredHasSubtype, then PumpEachCreatureYouControl{Others}).

func trig196Power(t *testing.T, g *game.Game, name string) int {
	t.Helper()
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			return effectstest.EffectivePower(t, g, c.InstanceID)
		}
	}
	t.Fatalf("no %s on the battlefield", name)
	return 0
}

// A Bear entering beside Bronzebeak Moa and Soul Warden: the pump and the
// gain touch nothing the other reads.
func TestTrig196BronzebeakMoaBesideSoulWardenDoesNotAsk(t *testing.T) {
	g, me := board8833(t, nil, "Bronzebeak Moa", "Soul Warden")
	life := me.Life
	before := trig196Power(t, g, "Bronzebeak Moa")
	if asked := cast8833(t, g, me, "Creature — Bear"); asked != nil {
		t.Fatalf("asked: %q", asked.TriggerOrderWhy)
	}
	if me.Life != life+1 {
		t.Errorf("life %d → %d, want Soul Warden's +1", life, me.Life)
	}
	if p := trig196Power(t, g, "Bronzebeak Moa"); p != before+3 {
		t.Errorf("the Moa's power is %d, want %d", p, before+3)
	}
}

// t196Landfall puts the named catalog permanents onto my battlefield,
// plays a land of that type by effect, settles the stack and returns the
// first order prompt.
func t196Landfall(t *testing.T, land, landType string, setup func(*game.Game), cards ...[3]string) (*game.Game, *game.Player, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	for _, c := range cards {
		effectstest.PushCatalogPermanent(g, me.ID, c[0], c[1], c[2], false)
	}
	if setup != nil {
		setup(g)
	}
	effectstest.ToMain(t, g)
	effectstest.B34LandEntersByEffect(t, g, me, land, landType)
	return g, me, t61Settle(t, g)
}

var (
	t196Lagac = [3]string{"Spitfire Lagac", "Creature — Elemental Lizard", "7215ca87-bbff-4c14-a1f5-de5ddd97c875"}
	t196Guul  = [3]string{"Guul Draz Overseer", "Creature — Vampire", "9eff1ce5-41e4-4ae6-9480-2b549c8546bd"}
)

// Spitfire Lagac's damage beside Courser of Kruphix's gain: no prompt,
// and each opponent loses 1.
func TestTrig196SpitfireLagacBesideCourserDoesNotAsk(t *testing.T) {
	var opp uuid.UUID
	var before int
	g, _, asked := t196Landfall(t, "Mountain", "Basic Land — Mountain", func(g *game.Game) {
		opp, before = g.Seats[1].ID, g.Seats[1].Life
	}, t196Lagac, t83Courser)
	if asked != nil {
		t.Fatalf("asked: %q", asked.TriggerOrderWhy)
	}
	for _, p := range g.Seats {
		if p.ID == opp && p.Life != before-1 {
			t.Errorf("the opponent's life is %d, want %d", p.Life, before-1)
		}
	}
}

// Guul Draz Overseer beside Courser of Kruphix: no prompt, and the other
// creatures get +2/+0 for a Swamp and +1/+0 for a Forest.
func TestTrig196GuulDrazOverseerBesideCourserDoesNotAsk(t *testing.T) {
	for _, land := range []struct {
		name, typeLine string
		want           int
	}{
		{"Swamp", "Basic Land — Swamp", 2},
		{"Forest", "Basic Land — Forest", 1},
	} {
		t.Run(land.name, func(t *testing.T) {
			g, _, asked := t196Landfall(t, land.name, land.typeLine, nil, t196Guul, t83Courser)
			if asked != nil {
				t.Fatalf("asked: %q", asked.TriggerOrderWhy)
			}
			for _, c := range g.Battlefield.Cards {
				want := c.Power + land.want
				if c.Name == "Guul Draz Overseer" {
					want = c.Power // it pumps only the others
				} else if c.Name != "Courser of Kruphix" {
					continue
				}
				if p := effectstest.EffectivePower(t, g, c.InstanceID); p != want {
					t.Errorf("%s's power is %d, want %d", c.Name, p, want)
				}
			}
		})
	}
}

// Rampaging Baloths makes a 4/4 Beast: the Overseer pumps it only if the
// Baloths resolve first, so the order shows and the batch still asks, and
// not because the Overseer's row is undescribed.
func TestTrig196GuulDrazOverseerBesideBalothsStillAsks(t *testing.T) {
	_, _, asked := t196Landfall(t, "Swamp", "Basic Land — Swamp", nil, t196Guul, t83Baloths)
	if asked == nil {
		t.Fatal("Guul Draz Overseer beside Rampaging Baloths' Beast did not ask")
	}
	if strings.Contains(asked.TriggerOrderWhy, "can't yet compare Guul Draz") {
		t.Errorf("asked as undescribed: %q", asked.TriggerOrderWhy)
	}
}
