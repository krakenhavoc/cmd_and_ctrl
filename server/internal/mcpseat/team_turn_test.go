package mcpseat

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_turn_test.go: at a Two-Headed Giant table a team's turn is each
// teammate's own turn (CR 805.4a, ADR 0248 §7), and turn.active_seat names
// only the first of the two. An agent in the team's second seat is on its
// own turn there, and so is one in the first.

// teamSeats is a four-seat table with teams, seats 0 and 1 against 2 and 3.
func teamSeats(ids ...uuid.UUID) []protocol.PlayerView {
	var out []protocol.PlayerView
	for i, id := range ids {
		out = append(out, protocol.PlayerView{ID: id.String(), Name: string(rune('A' + i)), Seat: i, Team: i/2 + 1})
	}
	return out
}

// teamTurn is a view of the first team's turn (shared) or, with shared
// false, of seat 0's own turn at a table of teams that take separate turns
// (Emperor, CR 809.4), which carries no active_team.
func teamTurn(ids []uuid.UUID, activeSeat int, shared bool, step string) *protocol.GameView {
	v := &protocol.GameView{State: "active", Seats: teamSeats(ids...),
		Turn: protocol.TurnView{Seq: 5, Number: 3, ActiveSeat: activeSeat, Step: step}}
	if shared {
		v.Turn.ActiveTeam = activeSeat/2 + 1
	}
	return v
}

func fourIDs() []uuid.UUID {
	return []uuid.UUID{uuid.New(), uuid.New(), uuid.New(), uuid.New()}
}

// Smart auto-pass stops in a teammate's own main phases and passes their
// own end step, as it does for the first player of the team.
func TestSmartPassKnowsATeamsTurnIsEachTeammates(t *testing.T) {
	ids := fourIDs()
	pass := legal.Move{Type: legal.TypePassPriority, Kind: legal.KindPass}
	land := legal.Move{Type: "play_land", Kind: legal.KindLand}
	instant := legal.Move{Type: legal.TypeCastSpell, Kind: legal.KindCast}
	for _, tc := range []struct {
		name       string
		seat       int
		active     int
		shared     bool
		step       string
		move       legal.Move
		wantPasses bool
	}{
		{"first teammate, own main", 0, 0, true, stepPrecombatMain, land, false},
		{"second teammate, own main", 1, 0, true, stepPrecombatMain, land, false},
		{"second teammate, own second main", 1, 0, true, stepPostcombatMain, land, false},
		{"second teammate, own end step", 1, 0, true, stepEnd, instant, true},
		{"second teammate, the other team's main", 1, 2, true, stepPrecombatMain, instant, true},
		{"second teammate, the other team's end step", 1, 2, true, stepEnd, instant, false},
		{"the other team's second seat, their opponents' end step", 3, 0, true, stepEnd, instant, false},
		{"teams with separate turns, a teammate's main", 1, 0, false, stepPrecombatMain, instant, true},
		{"teams with separate turns, a teammate's end step", 1, 0, false, stepEnd, instant, false},
	} {
		v := teamTurn(ids, tc.active, tc.shared, tc.step)
		if _, passes := smartPassApplies(v, ids[tc.seat].String(), []legal.Move{pass, tc.move}); passes != tc.wantPasses {
			t.Errorf("%s: passes = %v, want %v", tc.name, passes, tc.wantPasses)
		}
	}
	// A cast in the seat's own main phase is a play, not a response, in
	// the harness's reading too.
	v := teamTurn(ids, 0, true, stepPrecombatMain)
	for seat := range 2 {
		me := ids[seat].String()
		if IsResponse(v, me, instant) {
			t.Errorf("seat %d: a cast in its own main phase reads as a response", seat)
		}
		if r := ReadSmartPass(v, me, []legal.Move{pass, instant}); !r.Window || r.Pass || r.Respond {
			t.Errorf("seat %d: own main phase reads %+v, want a stop with no response", seat, r)
		}
	}
}

// my_turn_or_stack never passes on the team's turn, for either teammate.
func TestPassUntilMyTurnKnowsATeamsTurnIsEachTeammates(t *testing.T) {
	ids := fourIDs()
	moves := []legal.Move{{Type: legal.TypePassPriority, Kind: legal.KindPass}, {Type: "play_land", Kind: legal.KindLand}}
	for seat := range 4 {
		v := teamTurn(ids, 0, true, stepPrecombatMain)
		if _, passes := passUntilApplies(v, ids[seat].String(), moves); passes != (seat >= 2) {
			t.Errorf("seat %d on the first team's turn: passes = %v", seat, passes)
		}
		v = teamTurn(ids, 0, false, stepPrecombatMain)
		if _, passes := passUntilApplies(v, ids[seat].String(), moves); passes != (seat != 0) {
			t.Errorf("seat %d on seat 0's own turn: passes = %v", seat, passes)
		}
	}
}

// The start of the team's turn ends my_turn_or_stack for the second
// teammate, and the team's turn going on does not end it again.
func TestPassUntilMyTurnEndsAsTheTeamsTurnBegins(t *testing.T) {
	f := newFakeServer(t)
	s := newTestSeat(t, nil)
	joinFake(t, f, s)
	ids := []uuid.UUID{uuid.New(), f.playerID, f.oppID, uuid.New()}
	show := func(active int, step string) {
		t.Helper()
		v := *teamTurn(ids, active, true, step)
		v.ID, v.Turn.PriorityHolder = f.gameID.String(), 0
		f.setState(v, nil, false)
		waitFor(t, "the "+step+" view", func() bool {
			s.mu.Lock()
			defer s.mu.Unlock()
			return s.haveView && s.view.Turn.Step == step && s.view.Turn.ActiveSeat == active
		})
	}
	mode := func(set passMode) passMode {
		s.mu.Lock()
		defer s.mu.Unlock()
		if set != passNone {
			s.passMode = set
		}
		return s.passMode
	}
	show(2, stepEnd)
	mode(passOthers)
	show(0, "upkeep")
	if mode(passNone) != passNone {
		t.Error("my_turn_or_stack outlived the start of the team's turn")
	}
	mode(passOthers)
	show(0, "draw")
	if mode(passNone) != passOthers {
		t.Error("my_turn_or_stack ended again in the middle of the turn")
	}
	show(2, "upkeep")
	if mode(passNone) != passOthers {
		t.Error("the other team's turn ended my_turn_or_stack")
	}
}

// The second teammate's declare attackers window says what its pass does
// and offers "attack with all", as the first teammate's does.
func TestTheSecondTeammatesAttackWindowOffersAttackAll(t *testing.T) {
	ids := fourIDs()
	a, b := uuid.New(), uuid.New()
	attack := func(from uuid.UUID) legal.Move {
		return legal.Move{Type: legal.TypeDeclareAttacker, Kind: legal.KindAttack, Source: from,
			Params: mustJSON(map[string]any{"attacker": from.String(), "target": ids[2].String()})}
	}
	moves := []legal.Move{{Type: legal.TypePassPriority, Kind: legal.KindPass, Label: "Pass priority"}, attack(a), attack(b)}
	for seat := range 2 {
		v := teamTurn(ids, 0, true, stepDeclareAttackers)
		v.Turn.PriorityHolder = seat
		got := withAttackDeclaration(v, ids[seat].String(), moves, false)
		if len(got) != 4 || got[3].Type != typeDeclareAttackers || !strings.Contains(got[3].Label, "all 2 creatures") {
			t.Errorf("seat %d: no attack-all: %+v", seat, got)
		}
		if got[0].Label != attackPassLabel(0) {
			t.Errorf("seat %d: the pass reads %q", seat, got[0].Label)
		}
	}
	// A teammate who takes separate turns declares nothing on seat 0's.
	if got := withAttackDeclaration(teamTurn(ids, 0, false, stepDeclareAttackers), ids[1].String(), moves, false); len(got) != 3 {
		t.Errorf("a separate-turns teammate got an attack-all: %+v", got)
	}
}

// The line for a wait that timed out names both active players.
func TestTheWaitingLineNamesBothActivePlayers(t *testing.T) {
	ids := fourIDs()
	v := teamTurn(ids, 0, true, "upkeep")
	if got, want := waitingLine(v, ids[1].String()), "Turn 5 (round 3), upkeep. Active players: «A» (seat 0), you (seat 1). Waiting on «A» (seat 0) to use or pass priority."; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	v = teamTurn(ids, 0, false, "upkeep")
	if got := waitingLine(v, ids[1].String()); !strings.Contains(got, "Active player: «A» (seat 0). ") {
		t.Errorf("separate turns: %q", got)
	}
}

// #9630: a target line says "teammate" for a teammate, by player and by
// what they control. At a table without teams, Star's allies included (ADR
// 0252 §2), every other player is an opponent.
func TestATeammateIsNotCalledAnOpponent(t *testing.T) {
	ids := fourIDs()
	me := ids[1].String()
	v := teamTurn(ids, 0, true, "upkeep")
	card := protocol.CardView{InstanceID: uuid.NewString(), Name: "Bear", Controller: ids[0].String()}
	v.Battlefield.Cards = []protocol.CardView{card}
	want := func(kind, id, text string) {
		t.Helper()
		if got := targetRef(v, me, kind, id); got != text {
			t.Errorf("got %q, want %q", got, text)
		}
	}
	bear := "Bear [" + card.InstanceID + "] (battlefield, controlled by "
	want("player", ids[0].String(), "teammate «A» (seat 0)")
	want("player", me, "you (seat 1)")
	want("player", ids[2].String(), "opponent «C» (seat 2)")
	want("card", card.InstanceID, bear+"teammate «A» (seat 0))")

	v.Turn.ActiveTeam = 0 // an Emperor table: teams, separate turns
	want("player", ids[0].String(), "teammate «A» (seat 0)")

	for i := range v.Seats {
		v.Seats[i].Team = 0
		v.Seats[i].StarEnemies = []string{ids[3].String()}
	}
	want("player", ids[0].String(), "opponent «A» (seat 0)")
	want("card", card.InstanceID, bear+"opponent «A» (seat 0))")
}
