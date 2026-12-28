package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goad_teammate_test.go pins #8731 (judged108). At a Two-Headed Giant
// table Nelly Borca's "suspect target creature" (seed 10800001, round 7)
// went at the teammate's Blaster Hulk, the biggest body on the board, and
// Hot Pursuit's goad (10800000, round 7) at the teammate's Don Andres. The
// teammate's creature never attacks the bot (CR 102.3), so the goad turns
// nothing away, and the suspect stops it blocking for the team (CR
// 701.60c). Config.GoadSparesTeammate.

const nellyReason = "Nelly Borca — suspect target creature, then goad all suspected creatures"

// nellyPick is the bot's pick, seat 0 of team 1 attacking with Nelly.
// teams false seats the same board at a free-for-all table.
func nellyPick(t *testing.T, teams bool, tweak func(*heuristic.Config)) string {
	t.Helper()
	nelly := creature(cardID(1), 0, "Nelly Borca, Impulsive Accuser", 2, 4, keywords("vigilance"), attacking(2))
	hulk := creature(cardID(2), 1, "Blaster Hulk", 7, 7)
	ogre := creature(cardID(3), 2, "Ogre", 3, 3)
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	if teams {
		seats = teamSeats(30, 30)
	}
	ch := protocol.PendingChoiceView{
		ID: "suspect", Kind: "pick_target", Chooser: seatID(0).String(), Reason: nellyReason,
		Source: nelly.InstanceID, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
	}
	v := newView(seats, withBattlefield(nelly, hulk, ogre), withTurn(7, 0, "declare_attackers"), withChoice(ch))
	in := input(0, v,
		choiceMove(t, 0, "suspect", "Blaster Hulk", map[string]any{"target": cardTarget(hulk.InstanceID)}),
		choiceMove(t, 0, "suspect", "Ogre", map[string]any{"target": cardTarget(ogre.InstanceID)}),
	)
	return chose(t, in, decideWith(t, in, tweak))
}

func noGoadSparesTeammate(c *heuristic.Config) { c.GoadSparesTeammate = false }

func TestAGoadPickSparesTheTeammatesCreature(t *testing.T) {
	for _, tc := range []struct {
		name  string
		teams bool
		tweak func(*heuristic.Config)
		want  string
	}{
		{"2HG: the other team's creature", true, nil, "Ogre"},
		{"2HG, switch off: the teammate's biggest body", true, noGoadSparesTeammate, "Blaster Hulk"},
		// Guard: at a free-for-all table seat 1 is an opponent, and the
		// biggest body is the pick, as before.
		{"free-for-all: the biggest body", false, nil, "Blaster Hulk"},
		{"free-for-all, switch off", false, noGoadSparesTeammate, "Blaster Hulk"},
	} {
		if got := nellyPick(t, tc.teams, tc.tweak); got != tc.want {
			t.Errorf("%s: the heuristic suspected %q, want %q", tc.name, got, tc.want)
		}
	}
}
