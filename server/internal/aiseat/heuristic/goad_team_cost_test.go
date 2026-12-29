package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goad_team_cost_test.go pins #10118's Config.TeamGoadPickCost (data165,
// 2HG): a goad or suspect trigger's pick at the bot's own team's creature
// is a cost, not OwnPermanentTarget's pump plus. Seats 0 and 1 are team 1
// (teamSeats).

func noTeamGoadPickCost(c *heuristic.Config) { c.TeamGoadPickCost = false }

func soldierToken(id string, controller int) protocol.CardView {
	return creature(id, controller, "Soldier", 1, 1, func(c *protocol.CardView) { c.IsToken = true })
}

// Seed 16511000, round 7, seq 744: Vengeful Ancestor's "goad target
// creature" went at the teammate's Vampire token at +0.40, with the
// opposing Olivia, already goaded by the bot, at 0. The redundant pick
// costs the team nothing; the token would have to attack.
func vengefulPick(t *testing.T, teams bool, tweak func(*heuristic.Config)) string {
	t.Helper()
	ancestor := creature(cardID(1), 0, "Vengeful Ancestor", 3, 2, attacking(2))
	vampire := creature(cardID(2), 1, "Vampire", 1, 1, func(c *protocol.CardView) { c.IsToken = true })
	olivia := creature(cardID(3), 2, "Olivia, Opulent Outlaw", 3, 3, func(c *protocol.CardView) {
		c.GoadedBy = seatID(0).String()
		c.Suspected = true
	})
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	if teams {
		seats = teamSeats(30, 30)
	}
	ch := protocol.PendingChoiceView{
		ID: "goad", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "Vengeful Ancestor — goad target creature",
		Source: ancestor.InstanceID, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
	}
	v := newView(seats, withBattlefield(ancestor, vampire, olivia), withTurn(7, 0, "declare_attackers"), withChoice(ch))
	in := input(0, v,
		choiceMove(t, 0, "goad", "Vampire", map[string]any{"target": cardTarget(vampire.InstanceID)}),
		choiceMove(t, 0, "goad", "Olivia", map[string]any{"target": cardTarget(olivia.InstanceID)}),
	)
	return chose(t, in, decideWith(t, in, tweak))
}

func TestAGoadTriggerSparesTheTeamsOwnCreature(t *testing.T) {
	if got := vengefulPick(t, true, nil); got != "Olivia" {
		t.Errorf("2HG: the heuristic goaded %q, want the already goaded Olivia over the teammate's token", got)
	}
	if got := vengefulPick(t, true, noTeamGoadPickCost); got != "Vampire" {
		t.Errorf("2HG, switch off: the heuristic goaded %q; the test no longer shows the difference", got)
	}
	// Guard: at a free-for-all table seat 1 is an opponent; on and off agree.
	on, off := vengefulPick(t, false, nil), vengefulPick(t, false, noTeamGoadPickCost)
	if on != off {
		t.Errorf("free-for-all: the switch moved the pick from %q to %q", off, on)
	}
}

// Seed 16510000, round 5, seq 433: Nelly Borca's suspect had no legal
// opposing pick (Yawgmoth has protection from Humans), and every team
// creature priced +0.40, so the first listed, the teammate's Voice of
// Victory, was suspected. The cheapest body, a 1/1 Soldier, is taken.
func TestAForcedSuspectTakesTheTeamsCheapestBody(t *testing.T) {
	nelly := creature(cardID(1), 0, "Nelly Borca, Impulsive Accuser", 2, 4, keywords("vigilance"), attacking(2))
	voice := creature(cardID(2), 1, "Voice of Victory", 1, 3, keywords("mobilize"))
	trostani := creature(cardID(3), 1, "Trostani, Selesnya's Voice", 2, 5, func(c *protocol.CardView) { c.IsCommander = true })
	s1, s2 := soldierToken(cardID(4), 1), soldierToken(cardID(5), 1)
	ch := protocol.PendingChoiceView{
		ID: "suspect", Kind: "pick_target", Chooser: seatID(0).String(), Reason: nellyReason,
		Source: nelly.InstanceID, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
	}
	v := newView(teamSeats(30, 30), withBattlefield(nelly, voice, trostani, s1, s2), withTurn(5, 0, "declare_attackers"), withChoice(ch))
	in := input(0, v,
		choiceMove(t, 0, "suspect", "Voice of Victory", map[string]any{"target": cardTarget(voice.InstanceID)}),
		choiceMove(t, 0, "suspect", "Trostani", map[string]any{"target": cardTarget(trostani.InstanceID)}),
		choiceMove(t, 0, "suspect", "Nelly", map[string]any{"target": cardTarget(nelly.InstanceID)}),
		choiceMove(t, 0, "suspect", "Soldier", map[string]any{"target": cardTarget(s1.InstanceID)}),
		choiceMove(t, 0, "suspect", "Soldier 2", map[string]any{"target": cardTarget(s2.InstanceID)}),
	)
	if got := chose(t, in, decideWith(t, in, nil)); got != "Soldier" && got != "Soldier 2" {
		t.Errorf("the heuristic suspected %q, want a 1/1 Soldier token", got)
	}
	if got := chose(t, in, decideWith(t, in, noTeamGoadPickCost)); got != "Voice of Victory" {
		t.Errorf("switch off: the heuristic suspected %q; the test no longer shows the difference", got)
	}
}
