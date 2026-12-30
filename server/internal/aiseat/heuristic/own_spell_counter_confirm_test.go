package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_spell_counter_confirm_test.go pins Config.DeclineOwnSpellCounter
// (#10307): data185 seeds 18510002 and 18510008, where the token copy of
// Ulamog's Nullifier made under Ulalek could only aim its "counter target
// spell" at the original Nullifier, and the bot said yes.

const nullifierLabel = "Ulamog's Nullifier — you may put two cards your opponents own from exile into their owners' graveyards; if you do, counter target spell"

func ownCounterPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.DeclineOwnSpellCounter = on
	return heuristic.NewWithConfig(c)
}

// nullifierConfirm answers the token's confirm with its trigger aimed at
// the spell `target` controlled by seat `owner`, and teams set when mates.
func nullifierConfirm(t *testing.T, p *heuristic.Policy, owner int, mates bool) string {
	t.Helper()
	removes := []string{"remove", "makes_blocker"}
	token := creature(cardID(1), 0, "Ulamog's Nullifier", 2, 3, func(c *protocol.CardView) {
		c.IsToken = true
		c.Purpose = &protocol.PurposeView{Answers: &removes}
	})
	orig := spell(cardID(2), owner, "Ulamog's Nullifier", "{2}{U}{B}")
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	if mates {
		seats[0].Team, seats[1].Team, seats[2].Team, seats[3].Team = 1, 1, 2, 2
	}
	v := newView(seats,
		withBattlefield(token),
		withStack(orig),
		withTurn(28, 2, "end"),
		withChoice(protocol.PendingChoiceView{
			ID: "nul", Kind: "confirm", Chooser: seatID(0).String(), Source: token.InstanceID,
			Reason: "Ulamog's Nullifier — put two cards your opponents own from exile into their owners' graveyards? If you do, counter target spell.",
		}),
		withStackItems(
			protocol.StackItemView{ID: orig.InstanceID, Kind: "spell", Controller: seatID(owner).String(), Owner: seatID(owner).String(), SourceCardID: orig.InstanceID},
			protocol.StackItemView{
				ID: "nul-trigger", Kind: "triggered", Controller: seatID(0).String(), Owner: seatID(0).String(),
				SourceCardID: token.InstanceID, Label: nullifierLabel,
				Targets: []protocol.TargetRefView{{Kind: "card", ID: orig.InstanceID}},
			}),
	)
	in := input(0, v,
		choiceMove(t, 0, "nul", "yes", map[string]any{"apply": true}),
		choiceMove(t, 0, "nul", "no", map[string]any{"apply": false}),
	)
	return chose(t, in, decide(t, p, in))
}

func TestNullifierDeclinesToCounterItsOwnSpell(t *testing.T) {
	if got := nullifierConfirm(t, ownCounterPolicy(true), 0, false); got != "no" {
		t.Errorf("chose %q with the only target our own Nullifier, want no", got)
	}
	if got := nullifierConfirm(t, ownCounterPolicy(false), 0, false); got != "yes" {
		t.Errorf("switch off chose %q; the test no longer shows the difference", got)
	}
}

func TestNullifierDeclinesToCounterATeammatesSpell(t *testing.T) {
	if got := nullifierConfirm(t, ownCounterPolicy(true), 1, true); got != "no" {
		t.Errorf("chose %q with the only target the teammate's spell, want no", got)
	}
}

func TestNullifierStillCountersAnOpponentsSpell(t *testing.T) {
	if got := nullifierConfirm(t, ownCounterPolicy(true), 2, true); got != "yes" {
		t.Errorf("chose %q with the target an opponent's spell, want yes", got)
	}
	if got := nullifierConfirm(t, ownCounterPolicy(true), 1, false); got != "yes" {
		t.Errorf("chose %q with the target an opponent's spell (no teams), want yes", got)
	}
}
