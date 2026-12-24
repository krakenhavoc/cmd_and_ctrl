package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_draw_test.go is #7598's Config.DrawFindsLandDrop (land_draw.go).

func noLandDraw() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.DrawFindsLandDrop = false
	return heuristic.NewWithConfig(c)
}

// offeringTable is seed 7740007's window: seat 0's first main phase with
// nine mana, `played` lands played, Storm of Souls (which declares
// nothing) and Intellectual Offering (draw three, and an untap declared
// as a combat grant) in hand, and one opponent left with four cards.
func offeringTable(t *testing.T, played int) aiseat.Input {
	t.Helper()
	storm := sorcery(cardID(20), 0, "Storm of Souls", "{4}{R}{R}", nil)
	offering := spell(cardID(21), 0, "Intellectual Offering", "{4}{R}")
	offering.Purpose = &protocol.PurposeView{Draws: 3, Answers: &[]string{"combat_grant"}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(storm, offering), withLife(33), landPlayed(played)), newSeat(1, withHandCount(4), withLife(22))},
		withBattlefield(manaLands(9, 0, 100)...),
		withTurn(12, 0, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, storm.InstanceID, "Cast Storm of Souls"),
		castMove(t, 0, offering.InstanceID, "Cast Intellectual Offering"))
}

func TestDrawInstantThatMayFindTheLandDropIsNotHeldUp(t *testing.T) {
	in := offeringTable(t, 0)
	d := decide(t, noLandDraw(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold up: 5 mana for Intellectual Offering") {
		t.Fatalf("switch off: chose %q (%q), want the hold: the test shows nothing", got, d.Reason)
	}
	d = decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Intellectual Offering" {
		t.Errorf("chose %q (%q), want the draw, which may find this turn's land", got, d.Reason)
	}
}

// With the land drop made, or a land in hand for it, or in the second
// main phase, the hold stands.
func TestDrawInstantIsStillHeldUpWithNoLandToFind(t *testing.T) {
	made := offeringTable(t, 1)
	inHand := offeringTable(t, 0)
	mtn := land(cardID(30), 0)
	inHand.View.Seats[0].Hand.Cards = append(inHand.View.Seats[0].Hand.Cards, mtn)
	inHand.View.Seats[0].Hand.Count++
	inHand.Moves = append(inHand.Moves, landMove(t, 0, mtn.InstanceID))
	second := offeringTable(t, 0)
	second.View.Turn.Step = "postcombat_main"
	for name, in := range map[string]aiseat.Input{"drop made": made, "land in hand": inHand, "second main": second} {
		on, off := decide(t, heuristic.New(), in), decide(t, noLandDraw(), in)
		if on.Index != off.Index || strings.HasPrefix(chose(t, in, on), "Cast") {
			t.Errorf("%s: chose %q (%q), want what the switch off chose, %q", name, chose(t, in, on), on.Reason, chose(t, in, off))
		}
	}
}

// A 3/3 (+2.71) is worth more than Fact or Fiction cast now (+1.80) and
// less than Fact or Fiction held: the hold stands. Dropping it would tap
// the bot out for the 3/3 and find no land at all.
func TestHeldDrawIsNotSpentOnABetterCastForTheLandDrop(t *testing.T) {
	in := eotEdgeTable(t, 3)
	in.View.Seats[0].LandsPlayedThisTurn = 0
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold up: 4 mana for Fact or Fiction") {
		t.Errorf("chose %q (%q), want the hold", got, d.Reason)
	}
}

// A draw that is also an answer keeps its mana open: a modal counterspell
// offered for its draws, and an instant that draws and shields.
func TestDrawThatIsAnAnswerIsStillHeldUp(t *testing.T) {
	for name, set := range map[string]func(*protocol.CardView){
		"counterspell mode": func(c *protocol.CardView) {
			c.Modes = &protocol.ModeSpecView{Min: 1, Max: 2, Options: []protocol.ModeOptionView{
				{Label: "Counter target spell.", TargetMode: "stack_spell"},
				{Label: "Draw three cards.", Purpose: &protocol.PurposeView{Draws: 3, Answers: &[]string{"value"}}},
			}}
		},
		"removal": func(c *protocol.CardView) { c.Purpose.Answers = &[]string{"remove"} },
		"shield":  func(c *protocol.CardView) { c.Purpose.Answers = &[]string{"combat_grant", "protect"} },
	} {
		t.Run(name, func(t *testing.T) {
			in := offeringTable(t, 0)
			set(&in.View.Seats[0].Hand.Cards[1])
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold up: 5 mana for Intellectual Offering") {
				t.Errorf("chose %q (%q), want the answer held", got, d.Reason)
			}
		})
	}
}

// A counterspell that draws (Dismiss) guards the bot's life against
// Impact Tremors: its mana is held over a Fact or Fiction that would tap
// the bot out to look for the land drop.
func TestCounterspellThatDrawsIsHeldOverADrawForTheLandDrop(t *testing.T) {
	in := lifeGuardTable(t, 1, 3)
	seat := &in.View.Seats[0]
	seat.LandDropsPerTurn, seat.LandsPlayedThisTurn = 1, 0
	dismiss := counterspell(cardID(1))
	dismiss.Name, dismiss.ManaCost = "Dismiss", "{2}{R}{R}"
	dismiss.Purpose = &protocol.PurposeView{Draws: 1, Answers: &[]string{"remove"}}
	fof := redFactOrFiction(cardID(20))
	seat.Hand.Cards = []protocol.CardView{dismiss, fof}
	in.Moves = []legal.Move{passMove(0), castMove(t, 0, fof.InstanceID, "Cast Fact or Fiction")}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold up: 4 mana for Dismiss") {
		t.Errorf("chose %q (%q), want Dismiss's mana held", got, d.Reason)
	}
}

func TestBaselineDoesNotDrawForTheLandDrop(t *testing.T) {
	if heuristic.BaselineConfig().DrawFindsLandDrop || !heuristic.DefaultConfig().DrawFindsLandDrop {
		t.Error("DrawFindsLandDrop is off in BaselineConfig and on in DefaultConfig (#7598)")
	}
}
