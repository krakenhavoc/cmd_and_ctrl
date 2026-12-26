package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// return_surveil_kill_test.go pins #6699's Config.ReturnSeesSurveilKill
// (judged-56f79285-2100-s3 in small): Mirko's end-step return takes
// Whispering Snitch, whose surveil ping finishes the opponent at 1 once
// Tocasia's Dig Site surveils, over a 2/2 flier.

const mirkoReturn = "Mirko — you may return target creature card with power less than Mirko's from your graveyard"

// snitchInput: the bot (seat 0) picks Mirko's return between Snitch and a
// 2/2 flier. Seat 1 is at oppLife. digSite adds Tocasia's Dig Site on
// `lands` other lands.
func snitchInput(t *testing.T, oppLife, lands int, digSite bool) aiseat.Input {
	t.Helper()
	const choiceID = "choice-mirko"
	mirko := creature(cardID(1), 0, "Mirko, Obsessive Theorist", 4, 4, keywords("flying", "vigilance"))
	mirko.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: mirkoReturn,
		Purpose: &protocol.PurposeView{Fires: "your_end_step", Targets: &[]protocol.TargetPurposeView{{Slot: 0, Reanimates: true, LesserPower: true}}}}}
	snitch := creature(cardID(2), 0, "Whispering Snitch", 1, 3)
	snitch.ManaCost = "{1}{B}"
	snitch.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to each opponent, gain 1 life",
		Purpose: &protocol.PurposeView{Fires: "you_surveil", DamageEachOpponent: 1, LifeGain: 1}}}
	flier := creature(cardID(3), 0, "Wind Drake", 2, 2, keywords("flying"))
	flier.ManaCost = "{2}{U}"
	board := append([]protocol.CardView{mirko}, manaLands(lands, 0, 100)...)
	if digSite {
		site := land(cardID(4), 0)
		site.Name = "Tocasia's Dig Site"
		surveil := &protocol.PurposeView{Answers: &[]string{"value"}, Surveil: 1}
		site.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "{3}, {T}: Surveil 1.", TapCost: true, ManaCost: "{3}", Purpose: surveil}}
		site.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "{3}, {T}: Surveil 1.", Purpose: surveil}}
		board = append(board, site)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(20), withGraveyardCards(snitch, flier)), newSeat(1, withLife(oppLife)), newSeat(2, withLife(30))},
		withTurn(12, 0, "end"),
		withBattlefield(board...),
		withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "pick_target", Chooser: seatID(0).String(),
			Source: mirko.InstanceID, Reason: "target creature card with power less than Mirko's power from your graveyard",
			SharedTargetKey: "oracle|triggered|1|" + mirkoReturn + "|step0",
			PickTarget:      &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: []string{snitch.InstanceID, flier.InstanceID}}}))
	return input(0, v, []legal.Move{
		choiceMove(t, 0, choiceID, "Snitch", map[string]any{"target": map[string]any{"kind": "card", "id": snitch.InstanceID}}),
		choiceMove(t, 0, choiceID, "Drake", map[string]any{"target": map[string]any{"kind": "card", "id": flier.InstanceID}}),
	}...)
}

func TestReturnSeesSurveilKill(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.ReturnSeesSurveilKill = false
	for _, tc := range []struct {
		name    string
		oppLife int
		lands   int
		digSite bool
		cfg     heuristic.Config
		want    string
	}{
		{"an opponent at 1 and a Dig Site", 1, 4, true, heuristic.DefaultConfig(), "Snitch"},
		{"switch off", 1, 4, true, off, "Drake"},
		{"the opponent at 2", 2, 4, true, heuristic.DefaultConfig(), "Drake"},
		{"no surveil to make", 1, 4, false, heuristic.DefaultConfig(), "Drake"},
		{"the Dig Site's {3} unpaid", 1, 2, true, heuristic.DefaultConfig(), "Drake"},
	} {
		in := snitchInput(t, tc.oppLife, tc.lands, tc.digSite)
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(tc.cfg), in)); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
	}
}
