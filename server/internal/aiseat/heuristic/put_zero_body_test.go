package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// put_zero_body_test.go is judged32's Config.PutSeesZeroBody: a Walking
// Ballista put from hand enters with X = 0, a 0/0 that dies at once, so
// Kodama of the East Tree's put takes the land, or nothing, over it
// (judged-efde2bcc-1483-s0).

const kodamaPutID = "choice-kodama-put"

const kodamaPutReason = "Kodama of the East Tree — you may put a permanent card with equal or lesser mana value from your hand onto the battlefield"

func kodamaPick(t *testing.T, cfg heuristic.Config, opts ...protocol.CardView) string {
	t.Helper()
	ch := libraryChoice(kodamaPutID, kodamaPutReason, 0, 1, opts...)
	ch.ChooseDestination = "battlefield"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(opts...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(lands(10)...),
		withTurn(9, 0, "precombat_main"),
		withChoice(ch))
	moves := []legal.Move{choiceMove(t, 0, kodamaPutID, "choose nothing", ids())}
	for _, c := range opts {
		moves = append(moves, choiceMove(t, 0, kodamaPutID, "choose "+c.Name, ids(c.InstanceID)))
	}
	in := input(0, v, moves...)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func kodamaHand() []protocol.CardView {
	ballista := creature(cardID(1), 0, "Walking Ballista", 0, 0)
	ballista.ManaCost, ballista.TypeLine = "{X}{X}", "Artifact Creature — Construct"
	// The rows and the X entry counters the live view carries.
	ping := []protocol.TargetPurposeView{{Slot: 0, Damage: 1}}
	pump := []string{"pump"}
	ballista.Purpose = &protocol.PurposeView{EntryCounters: &[]protocol.EntryCounterView{{Kind: "+1/+1", AmountIsX: true}}}
	ballista.AbilityRows = []protocol.AbilityRowView{
		{Kind: "static", Label: "Enters with +1/+1 counters, based on how it was cast."},
		{Kind: "activated", Label: "{4}: Put a +1/+1 counter on this creature.", Purpose: &protocol.PurposeView{Answers: &pump}},
		{Kind: "activated", Label: "Remove a +1/+1 counter from this creature: It deals 1 damage to any target.", Purpose: &protocol.PurposeView{Targets: &ping}},
	}
	stream := land(cardID(2), 0)
	stream.Name, stream.TypeLine = "Prairie Stream", "Land — Plains Island"
	return []protocol.CardView{ballista, stream}
}

func TestPutZeroBodySwitch(t *testing.T) {
	if heuristic.BaselineConfig().PutSeesZeroBody || !heuristic.DefaultConfig().PutSeesZeroBody {
		t.Error("want PutSeesZeroBody on in DefaultConfig and off in BaselineConfig")
	}
}

// The judged window: the land, not the Ballista that dies as a 0/0.
// With the switch off, the Ballista's cast price at X=0 wins, as in game.
func TestKodamaPutsTheLandOverAZeroBodyBallista(t *testing.T) {
	if got := kodamaPick(t, heuristic.DefaultConfig(), kodamaHand()...); got != "choose Prairie Stream" {
		t.Errorf("chose %q, want Prairie Stream over a Ballista that enters as a 0/0", got)
	}
	off := heuristic.DefaultConfig()
	off.PutSeesZeroBody = false
	if got := kodamaPick(t, off, kodamaHand()...); got != "choose Walking Ballista" {
		t.Errorf("switch off chose %q, want the old pick, Walking Ballista", got)
	}
}

// With only the Ballista to put, the bot puts nothing and keeps the card.
func TestKodamaPutsNothingOverALoneBallista(t *testing.T) {
	if got := kodamaPick(t, heuristic.DefaultConfig(), kodamaHand()[0]); got != "choose nothing" {
		t.Errorf("chose %q, want nothing: the Ballista would die at once", got)
	}
}
