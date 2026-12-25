package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_entries_test.go is #7627's Config.PriceTapEntries: a trigger that
// declares it only taps its pick (TargetPurpose.Taps) is aimed where the
// tap does something.

func withoutTapEntries() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceTapEntries = false })
}

func cardPickMoves(t *testing.T, ids ...string) []legal.Move {
	t.Helper()
	var moves []legal.Move
	for _, id := range ids {
		moves = append(moves, choiceMove(t, 0, "c1", "target", map[string]any{"target": map[string]string{"kind": "card", "id": id}}))
	}
	return moves
}

// tapTrigger is the bot's own trigger asking for its target, with another
// declared row beside it so that the prompt's key has to name the row.
func tapTrigger(t *testing.T, step, label, taps string, board ...protocol.CardView) protocol.GameView {
	t.Helper()
	entry := []protocol.TargetPurposeView{{Taps: taps}}
	other := []protocol.TargetPurposeView{{Damage: 5}}
	src := creature(cardID(1), 0, "Merrow Reejerey", 2, 2, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{
			{Kind: "triggered", Label: "It deals 5 damage to target creature", Purpose: &protocol.PurposeView{Targets: &other}},
			{Kind: "triggered", Label: label, Purpose: &protocol.PurposeView{Targets: &entry}},
		}
	})
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(9)), newSeat(2, withLife(30))},
		withBattlefield(append([]protocol.CardView{src}, board...)...), withTurn(7, 0, step),
		withChoice(protocol.PendingChoiceView{ID: "c1", Kind: "pick_target", Source: cardID(1), Reason: "target creature",
			SharedTargetKey: "x|triggered|1|Merrow Reejerey — " + label + "|step0", PickTarget: &protocol.LegalTargetsView{}}))
}

func TestATapTriggerIsAimedWhereItDoesSomething(t *testing.T) {
	big := creature(cardID(10), 1, "Sludge Monster", 6, 6, func(c *protocol.CardView) { c.Tapped = true })
	blocker := creature(cardID(11), 1, "Blistercoil Weird", 1, 1)
	far := creature(cardID(20), 2, "Nelly Borca", 10, 12)
	ownTapped := creature(cardID(2), 0, "Hazel's Brewmaster", 6, 7, func(c *protocol.CardView) { c.Tapped = true })
	ownUp := creature(cardID(3), 0, "Admiral Brass", 3, 3, func(c *protocol.CardView) { c.SummoningSick = true })
	for _, tc := range []struct {
		name, label, taps string
		board             []protocol.CardView
		picks             []string
		want, off         int
	}{
		{"a tapped creature is not tapped again", "tap target creature", "tap",
			[]protocol.CardView{big, blocker}, []string{cardID(10), cardID(11)}, 1, 0},
		{"the player lowest on life is opened", "tap target creature", "tap",
			[]protocol.CardView{blocker, far}, []string{cardID(20), cardID(11)}, 1, 0},
		{"its own tapped creature untaps before a tapped one of theirs", "tap or untap target permanent", "tap_or_untap",
			[]protocol.CardView{big, ownTapped}, []string{cardID(10), cardID(2)}, 1, 0},
		{"a tap-only trigger that must hit something hits a tapped creature, not its own", "tap target creature", "tap",
			[]protocol.CardView{big, ownUp}, []string{cardID(3), cardID(10)}, 1, 0},
	} {
		v := tapTrigger(t, "precombat_main", tc.label, tc.taps, tc.board...)
		moves := cardPickMoves(t, tc.picks...)
		if i, why := decideOn(t, heuristic.New(), v, moves...); i != tc.want {
			t.Errorf("%s: picked %d (%s), want %d", tc.name, i, why, tc.want)
		}
		if i, why := decideOn(t, withoutTapEntries(), v, moves...); i != tc.off {
			t.Errorf("%s: with the switch off picked %d (%s), want %d", tc.name, i, why, tc.off)
		}
	}
}
