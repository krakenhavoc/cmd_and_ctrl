package aiseat_test

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mode_flicker_bot_test.go is #8029 through the real Charming Prince: its
// third bullet declares its pick's delayed flicker, the mode pick prices
// it by the enters trigger it repeats, and the trigger's pick_target names
// the bullet's purpose so the flicker goes at that creature.

const (
	botCharmingPrinceOracle = "c48d844c-3976-4fa5-8e0d-3f0e535e7619"
	botCloudblazerOracle    = "f84d1291-1f82-4b67-a26e-b79624b4ce1d"
)

func TestHeuristicCharmingPrinceFlickersCloudblazer(t *testing.T) {
	g := newSettledTable(t, 8029)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	me.Hand.Cards = nil
	blazer := game.Card{InstanceID: uuid.New(), Name: "Cloudblazer", OracleID: botCloudblazerOracle,
		TypeLine: "Creature — Human Scout", ManaCost: "{3}{W}{U}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
	blazer.AddKnowersAll(seatIDs(g))
	g.Battlefield.PushTop(blazer)
	colossus := putCreature(g, me, "Colossus", 6, 6)
	prince := game.Card{Name: "Charming Prince", OracleID: botCharmingPrinceOracle,
		TypeLine: "Creature — Human Noble", ManaCost: "{1}{W}", Power: 2, Toughness: 2}
	pc := enterOwingModePick(t, g, me, prince, 0)

	view, ok := bulletsFor(g, me.ID, pc.ID)
	if !ok {
		t.Fatal("no mode_pick view")
	}
	flicker := view.ModeBullets[slices.Index(view.ModeIndexes, 2)]
	if flicker.Purpose == nil || flicker.Purpose.Targets == nil || !(*flicker.Purpose.Targets)[0].FlickersLater {
		t.Fatalf("the flicker bullet's purpose = %+v, want a delayed flicker of its pick", flicker.Purpose)
	}
	off := heuristic.DefaultConfig()
	off.ModeFlickerPicks = false
	if got := decidedModes(t, g, me, heuristic.NewWithConfig(off)); slices.Equal(got, []int{2}) {
		t.Fatalf("with ModeFlickerPicks off the bot already flickers: the test shows nothing")
	}
	if got := decidedModes(t, g, me, heuristic.New()); !slices.Equal(got, []int{2}) {
		t.Fatalf("chose modes %v, want the flicker [2]: Cloudblazer draws two again", got)
	}
	if err := g.ResolveModePick(pc.ID, me.ID, []int{2}); err != nil {
		t.Fatalf("mode: %v", err)
	}
	var target *protocol.PendingChoiceView
	pvs := protocol.ViewOfGameFor(g, me.ID.String()).PendingChoices
	for i := range pvs {
		if pvs[i].Kind == "pick_target" {
			target = &pvs[i]
		}
	}
	if target == nil || target.TargetModePurpose == nil || target.TargetModePurpose.Targets == nil ||
		!(*target.TargetModePurpose.Targets)[0].FlickersLater {
		t.Fatalf("the trigger's pick_target = %+v, want target_mode_purpose with the delayed flicker", target)
	}
	driveChoices(t, g, heuristic.New(), me.ID, 4)
	for i := 0; i < 16 && (g.Stack.Size() > 0 || len(g.StackMeta) > 0 || len(g.PendingTriggers) > 0); i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if g.Battlefield.Contains(blazer.InstanceID) || !g.Battlefield.Contains(colossus) {
		t.Errorf("the flicker took the wrong creature: Cloudblazer on the battlefield %v, Colossus %v",
			g.Battlefield.Contains(blazer.InstanceID), g.Battlefield.Contains(colossus))
	}
}
