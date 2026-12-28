package botarena

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func TestTeamOrderKeepsTeammatesTogether(t *testing.T) {
	sides := map[int]int{}
	for g := 0; g < 8; g++ {
		o := TeamOrder(g, true)
		for p, k := range o {
			if mateK := o[p^1]; k/2 != mateK/2 {
				t.Fatalf("game %d: chair %d holds spec %d beside spec %d, not its teammate", g, p, k, mateK)
			}
		}
		sides[o[0]/2]++
	}
	if sides[0] != 4 || sides[1] != 4 {
		t.Errorf("over 8 games team 1's side went to spec pairs %v, want 4 each", sides)
	}
	if o := TeamOrder(3, false); o[0] != 0 || o[3] != 3 {
		t.Errorf("no rotation: %v", o)
	}
}

// ADR 0250 §12: EmperorTeamOrderOf keeps each run of cfg.Seats one team,
// is EmperorTeamOrder at three and two, and over size×teams games puts
// every spec in its team's emperor chair and every team in every place.
func TestEmperorTeamOrderOfLargerTeams(t *testing.T) {
	for i := range 12 {
		a, b := EmperorTeamOrder(i, true), EmperorTeamOrderOf(i, true, 3, 2)
		for k := range a {
			if a[k] != b[k] {
				t.Fatalf("game %d: EmperorTeamOrder %v, EmperorTeamOrderOf(3, 2) %v", i, a, b)
			}
		}
	}
	for _, c := range []struct{ size, teams int }{{4, 2}, {5, 2}, {3, 3}} {
		n := c.size * c.teams
		emperorChair := map[int]int{}
		place := map[[2]int]int{}
		for i := range n {
			order := EmperorTeamOrderOf(i, true, c.size, c.teams)
			for pos, spec := range order {
				if spec/c.size != order[(pos/c.size)*c.size]/c.size {
					t.Fatalf("%d×%d game %d: %v splits a team", c.teams, c.size, i, order)
				}
				if pos%c.size == (c.size-1)/2 {
					emperorChair[spec]++
				}
				place[[2]int{spec / c.size, pos / c.size}]++
			}
		}
		for spec := range n {
			if emperorChair[spec] != c.teams {
				t.Errorf("%d×%d: spec %d took the emperor chair %d times in %d games, want %d", c.teams, c.size, spec, emperorChair[spec], n, c.teams)
			}
		}
		for team := range c.teams {
			for p := range c.teams {
				if got := place[[2]int{team, p}]; got != c.size*c.size {
					t.Errorf("%d×%d: team %d sat in place %d %d chair-games, want %d", c.teams, c.size, team, p, got, c.size*c.size)
				}
			}
		}
	}
}

func TestTeamFireCountsOnlyTeammates(t *testing.T) {
	z := func() [][]int { return [][]int{{0, 0, 0, 0}, {0, 0, 0, 0}, {0, 0, 0, 0}, {0, 0, 0, 0}} }
	turn := PressureTurn{Attacks: z(), Damage: z(), LifeLoss: z(), Removed: z(), Targeted: z()}
	turn.Attacks[0][2] = 3 // at the other team: not fire
	turn.Attacks[2][3] = 1
	turn.Removed[1][0] = 2
	turn.Damage[3][2] = 4
	r := GameResult{Pressure: &PressureReport{Turns: []PressureTurn{turn}}, Winner: -1, Winners: []int{2, 3}}
	got := TeamFireOf(r)
	if got != (TeamFire{Attacks: 1, Damage: 4, Removed: 2}) || !got.Any() {
		t.Errorf("TeamFireOf = %+v", got)
	}
	if w := TeamWinner(r); w != 2 {
		t.Errorf("TeamWinner = %d, want 2", w)
	}
	r.Winners = []int{0, 3}
	if w := TeamWinner(r); w != 0 {
		t.Errorf("split winners: TeamWinner = %d, want 0", w)
	}
}

// #8598: at a Two-Headed Giant table pressure's threat leader is an
// opponent, never the seat's teammate.
func TestPressureThreatLeaderSkipsTheTeammate(t *testing.T) {
	cfg := Config{
		Seats: []SeatSpec{
			{Tier: tiers.Heuristic}, {Tier: tiers.Heuristic}, {Tier: tiers.Heuristic}, {Tier: tiers.Heuristic},
		},
		Games: 1, Seed: 1190000, TurnBudget: 10, Wall: 2 * time.Minute, Lockstep: true, Pressure: true,
		TwoHeadedGiant: true, Runner: aiseat.Config{BlockGrace: -1},
	}
	res, err := Play(context.Background(), cfg, cfg.Seed, TeamOrder(0, false))
	if err != nil {
		t.Fatalf("Play: %v", err)
	}
	if res.Pressure == nil || len(res.Pressure.Turns) == 0 {
		t.Fatal("no pressure recorded")
	}
	for _, tn := range res.Pressure.Turns {
		for me, lead := range tn.ThreatLeader {
			if lead >= 0 && TeamOfPosition(lead) == TeamOfPosition(me) {
				t.Errorf("turn %d: seat %d's threat leader is its teammate %d (%v)", tn.Seq, me, lead, tn.ThreatLeader)
			}
		}
	}
}

// #8598: the Play tables of a Two-Headed Giant run count a team's win as
// each of its seats', against a null of 1/2; a free-for-all run still
// counts a game with several winners as undecided.
func TestPlayTotalsCountATeamWin(t *testing.T) {
	seats := func() []SeatResult {
		out := make([]SeatResult, 4)
		for p := range out {
			out[p] = SeatResult{Position: p, Spec: SeatSpec{Tier: tiers.Heuristic}}
		}
		return out
	}
	games := []GameResult{
		{Seats: seats(), Winner: -1, Winners: []int{2, 3}},
		{Seats: seats(), Winner: -1, Winners: []int{0, 1}},
		{Seats: seats(), Winner: -1},
	}
	team := newRunAcc(4)
	team.twoHeadedGiant()
	ffa := newRunAcc(4)
	for _, g := range games {
		team.add(g)
		ffa.add(g)
	}
	var ts, fs Summary
	team.fill(&ts, 4)
	ffa.fill(&fs, 4)
	h := string(tiers.Heuristic)
	if got := ts.PerPolicy[h]; got.Games != 12 || got.Wins != 4 || got.Losses != 4 || got.Draws != 4 || got.Decided != 8 || got.Null != 0.5 {
		t.Errorf("Two-Headed Giant totals = games %d wins %d losses %d draws %d decided %d null %v",
			got.Games, got.Wins, got.Losses, got.Draws, got.Decided, got.Null)
	}
	if got := fs.PerPolicy[h]; got.Decided != 0 || got.Draws != 12 || got.Null != 0.25 {
		t.Errorf("free-for-all totals = decided %d draws %d null %v", got.Decided, got.Draws, got.Null)
	}
}

// #8523: the pressure record says which removals of a player's
// permanents were aimed at them, and charges a permanent whose control
// changed (a deploy, CR 804.2) to the player who controlled it, not to
// its owner.
func TestPressureRemovedTargetedAndHeld(t *testing.T) {
	g := game.NewGame()
	for _, name := range []string{"A", "B"} {
		if _, err := g.AddPlayer(name, []game.Card{game.NewCard("basic-filler", uuid.Nil)}); err != nil {
			t.Fatal(err)
		}
	}
	a, b := g.Seats[0], g.Seats[1]
	deployed, aimedAt, swept := uuid.New(), uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{deployed, aimedAt, swept} {
		b.Graveyard.Cards = append(b.Graveyard.Cards, game.Card{InstanceID: id, Owner: b.ID})
	}
	leave := func(id uuid.UUID) game.Event {
		return game.Event{Kind: game.EventZoneMove, CardID: id, OldZone: game.ZoneBattlefield, NewZone: game.ZoneGraveyard,
			LeaveCause: game.LeaveCauseDestroy, LeaveController: a.ID}
	}
	g.Events = []game.Event{
		{Kind: game.EventTurnBegan, Amount: 1},
		{Kind: game.EventControlChanged, Actor: a.ID, Target: b.ID, CardID: deployed},
		leave(deployed),
		{Kind: game.EventBecomesTarget, Actor: a.ID, Target: aimedAt},
		leave(aimedAt),
		leave(swept),
	}
	rep := newPressureWatch([]uuid.UUID{a.ID, b.ID}).report(g)
	if len(rep.Turns) != 1 {
		t.Fatalf("turns %+v", rep.Turns)
	}
	tr := rep.Turns[0]
	// The deployed permanent was A's when A's effect destroyed it, so it
	// is no harm to B.
	if tr.Removed[0][1] != 2 || tr.RemovedTargeted[0][1] != 1 {
		t.Errorf("Removed[0][1] %d, RemovedTargeted[0][1] %d; want 2 (the aimed and the swept) and 1 (the aimed)", tr.Removed[0][1], tr.RemovedTargeted[0][1])
	}
}
