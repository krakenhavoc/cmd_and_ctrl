package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// threaten_team_test.go is #10435 (threaten.go): at a Two-Headed Giant
// table a threaten's pick of the teammate's ready creature is the bot's
// own, since the team shares the turn and the creature attacks anyway.

// teamRecruiterPick is the name the bot's Recruiter trigger takes from
// board at a four-seat table, the bot (0) with seat 1 against 2 and 3,
// as a Two-Headed Giant table when shared is set.
func teamRecruiterPick(t *testing.T, p *heuristic.Policy, shared bool, board ...protocol.CardView) string {
	t.Helper()
	// The game's Recruiter was ready: another Pirate's entry fired it.
	r := recruiterCard(true)
	r.SummoningSick = false
	choice := cardID(90)
	key := "recruiter|triggered|0|" + recruiterRow + "|step0"
	ids := []string{r.InstanceID}
	for _, c := range board {
		ids = append(ids, c.InstanceID)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(30)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(append([]protocol.CardView{r}, board...)...), withTurn(9, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choice, Kind: "pick_target", Chooser: seatID(0).String(), Source: r.InstanceID,
			PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: ids}, SharedTargetKey: key,
		}))
	if shared {
		twoHeadedGiant(&v)
	}
	var moves []legal.Move
	for _, c := range append([]protocol.CardView{r}, board...) {
		moves = append(moves, choiceMove(t, 0, choice, c.Name, map[string]any{
			"targets": []map[string]any{{"kind": "card", "id": c.InstanceID}},
		}))
	}
	in := input(0, v, moves...)
	return chose(t, in, decide(t, p, in))
}

// The miss: data202's seed 20210201, turn 9, seq 1275. Coercive
// Recruiter's steal took the teammate's untapped, ready Nightmare
// Shepherd (+1.33), which attacked that turn anyway, over the
// teammate's summoning-sick Angel token that the haste lets attack
// (+1.31). The opposing team's creatures were worth less to take.
func TestThreatenDoesNotTakeTheTeammatesReadyCreature(t *testing.T) {
	shepherd := creature(cardID(1), 1, "Nightmare Shepherd", 4, 4, keywords("flying"))
	angel := creature(cardID(2), 1, "Angel", 4, 4, keywords("flying"))
	angel.SummoningSick = true
	myr := creature(cardID(4), 3, "Palladium Myr", 2, 2)
	myr.SummoningSick = true
	if got := teamRecruiterPick(t, heuristic.New(), true, shepherd, angel, myr); got == "Nightmare Shepherd" {
		t.Errorf("Two-Headed Giant: took %q, which attacks this turn without the steal", got)
	}
	// With the switch off, develop's pick comes back.
	off := withConfig(func(c *heuristic.Config) { c.StealOwnDeclined = false })
	if got := teamRecruiterPick(t, off, true, shepherd, angel, myr); got != "Nightmare Shepherd" {
		t.Errorf("StealOwnDeclined off: took %q, want develop's Nightmare Shepherd", got)
	}
}

// The guards: a teammate's summoning-sick creature still gains the
// haste, and at a free-for-all table seat 1 is an opponent whose ready
// flyer is still the best steal.
func TestThreatenStillHastesTheTeammatesSickCreature(t *testing.T) {
	shepherd := creature(cardID(1), 1, "Nightmare Shepherd", 4, 4, keywords("flying"))
	shepherd.SummoningSick = true
	bear := creature(cardID(3), 2, "Grizzly Bears", 2, 2)
	bear.Tapped = true
	if got := teamRecruiterPick(t, heuristic.New(), true, shepherd, bear); got != "Nightmare Shepherd" {
		t.Errorf("Two-Headed Giant: took %q, want the teammate's sick Nightmare Shepherd hasted", got)
	}
	shepherd.SummoningSick = false
	if got := teamRecruiterPick(t, heuristic.New(), false, shepherd, bear); got != "Nightmare Shepherd" {
		t.Errorf("free-for-all: took %q, want the opponent's Nightmare Shepherd", got)
	}
}
