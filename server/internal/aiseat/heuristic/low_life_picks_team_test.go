package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// low_life_picks_team_test.go pins #8653 (data122, seed 12220505): at a
// Two-Headed Giant table at low life, Config.LowLifePicks read the
// teammate's seat as the next attacker. So Overseer of the Damned's
// "destroy target creature" went at the teammate's Experiment Twelve,
// and was then declined. The teammate never attacks the bot (CR 102.3),
// so the other team's flier is the attack to stop. Config.LowLifeSkipsTeammate.

// lowLifeTeamStun is what the bot, seat 0 of team 1 on life, stuns on
// its own team's turn. Seat 1 is its teammate; seats 2 and 3 the other
// team.
func lowLifeTeamStun(t *testing.T, on bool, life int, cards ...protocol.CardView) string {
	t.Helper()
	const key = "b1d2|triggered|0|Stunner — tap target creature and put a stun counter on it|step0"
	src := creature(cardID(1), 0, "Stunner", 2, 2)
	src.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Tap target creature and put a stun counter on it"}}
	v := newView(teamSeats(life, 30),
		withTurn(8, 0, "precombat_main"),
		withBattlefield(append([]protocol.CardView{src, creature(cardID(2), 0, "Ingenious Leonin", 4, 4)}, cards...)...),
		withChoice(protocol.PendingChoiceView{ID: "stun", Kind: "pick_target", Chooser: seatID(0).String(), Source: cardID(1),
			Reason: "target creature", SharedTargetKey: key, PickTarget: &protocol.LegalTargetsView{}}))
	in := input(0, v)
	for _, c := range cards {
		in.Moves = append(in.Moves, choiceMove(t, 0, "stun", c.Name, map[string]any{"target": cardTarget(c.InstanceID)}))
	}
	cfg := heuristic.DefaultConfig()
	cfg.LowLifeSkipsTeammate = on
	d := decide(t, heuristic.NewWithConfig(cfg), in)
	t.Logf("on=%v life=%d: %s", on, life, d.Reason)
	return chose(t, in, d)
}

func TestALowLifeStunSkipsTheTeammatesCreature(t *testing.T) {
	// The teammate's flier is the bigger body, and the turn order puts
	// the teammate's seat first; only the other team's Drake can
	// attack the bot.
	mates := creature(cardID(10), 1, "Experiment Twelve", 5, 5, keywords("flying"))
	mates.Tapped = true // it attacked this turn, so it blocks nothing
	theirs := creature(cardID(11), 2, "Drake", 3, 3, keywords("flying"))
	if got := lowLifeTeamStun(t, true, 3, mates, theirs); got != "Drake" {
		t.Errorf("stunned %q at 3 life, want the other team's flier", got)
	}
	if got := lowLifeTeamStun(t, false, 3, mates, theirs); got != "Experiment Twelve" {
		t.Errorf("switch off stunned %q; the test no longer shows the difference", got)
	}
}

// The teammate's untapped creatures block beside the bot's (CR
// 805.10d): three Ogres against the bot's Stunner and Leonin put one
// through for the kill, but not once the teammate's wall blocks too, so
// the other opponent's flier is the attack to stop.
func TestALowLifeStunCountsTheTeammatesBlockers(t *testing.T) {
	wall := creature(cardID(10), 1, "Wall of Stone", 0, 8, keywords("defender"))
	ogre := creature(cardID(11), 2, "Ogre", 3, 3)
	ogre2 := creature(cardID(12), 2, "Ogre Two", 3, 3)
	ogre3 := creature(cardID(13), 2, "Ogre Three", 3, 3)
	drake := creature(cardID(14), 3, "Drake", 3, 3, keywords("flying"))
	if got := lowLifeTeamStun(t, true, 3, ogre, ogre2, ogre3, drake); got == "Drake" {
		t.Fatalf("without the teammate's wall the pick is %q; the Ogres no longer make the first lethal attack", got)
	}
	if got := lowLifeTeamStun(t, true, 3, wall, ogre, ogre2, ogre3, drake); got != "Drake" {
		t.Errorf("stunned %q at 3 life, want the flier the team's blockers can't stop", got)
	}
	if got := lowLifeTeamStun(t, false, 3, wall, ogre, ogre2, ogre3, drake); got == "Drake" {
		t.Errorf("switch off stunned the Drake; the test no longer shows the difference")
	}
}
