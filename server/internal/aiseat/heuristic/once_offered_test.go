package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// once_offered_test.go — #7269: a cast the window offers once is not held.

// suspendUpkeep is data29's 395200 B, turn 5, cut down: the bot's upkeep,
// Suspended Sentence's last time counter gone, and a 2/2 commander at
// seat 1, the kind of pick #6626's keep holds the only answer back from.
// The resolution prompt offers the free cast and the decline, no pass.
func suspendUpkeep(t *testing.T) aiseat.Input {
	t.Helper()
	const choiceID = "00000000-0000-4000-8000-000000000029"
	bear := creature(cardID(1), 1, "Bear", 2, 2, func(c *protocol.CardView) { c.IsCommander = true })
	sentence := spell(cardID(9), 0, "Suspended Sentence", "{3}{B}")
	sentence.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withHandCount(5)), newSeat(2, withHandCount(5))},
		withBattlefield(append([]protocol.CardView{bear}, manaLands(4, 0, 100)...)...),
		withExile(sentence), withTurn(9, 0, "upkeep"),
		withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "resolution_cast", Chooser: seatID(0).String(),
			Options: []protocol.CardView{sentence}}))
	cast := castMove(t, 0, sentence.InstanceID, "Suspend: Cast Suspended Sentence from exile targeting Bear", cardTarget(bear.InstanceID))
	cast.ResolutionCast = choiceID
	cast.Params = mustJSON(t, map[string]any{"instance_id": sentence.InstanceID, "from_zone": "exile",
		"resolution_cast": choiceID, "targets": []map[string]string{cardTarget(bear.InstanceID)}})
	decline := choiceMove(t, 0, choiceID, "Suspend: don't cast", map[string]any{})
	decline.AlwaysLegal, decline.ResolutionCast = true, choiceID
	return input(0, v, cast, decline)
}

// The suspended card is cast: declining leaves it in exile for good. With
// the switch off, the keep sets the cast aside and the fallback declines.
func TestSuspendedRemovalIsCastNotKept(t *testing.T) {
	in := suspendUpkeep(t)
	for _, tc := range []struct {
		name   string
		policy *heuristic.Policy
		want   string
	}{
		{"on", heuristic.New(), "Suspend: Cast Suspended Sentence from exile targeting Bear"},
		{"off", withConfig(func(c *heuristic.Config) { c.OnceOfferedCastsSkipHolds = false }), "Suspend: don't cast"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := decide(t, tc.policy, in)
			if got := chose(t, in, d); got != tc.want {
				t.Errorf("chose %q (%q), want %q", got, d.Reason, tc.want)
			}
		})
	}
	if heuristic.BaselineConfig().OnceOfferedCastsSkipHolds {
		t.Fatal("baseline must hold once-offered casts as before")
	}
}

// The same removal in the hand, with a pass on offer, is still kept for a
// real threat: only the once-offered cast changed.
func TestKeptAnswerInHandIsStillKept(t *testing.T) {
	bear := creature(cardID(1), 1, "Bear", 2, 2, func(c *protocol.CardView) { c.IsCommander = true })
	in, label := keepTable(t, bear, 5)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) == label {
		t.Errorf("cast %q from the hand (%q), want it kept", label, d.Reason)
	}
}
