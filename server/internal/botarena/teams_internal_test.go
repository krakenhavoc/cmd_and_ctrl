package botarena

import (
	"context"
	"math"
	"strings"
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
	ParallelGame(t) // #10342: a lockstep game, beside the others like it
	cfg := Config{
		Seats: []SeatSpec{
			{Tier: tiers.Heuristic}, {Tier: tiers.Heuristic}, {Tier: tiers.Heuristic}, {Tier: tiers.Heuristic},
		},
		Games: 1, Seed: 1190000, TurnBudget: 10, Wall: 10 * time.Minute, Lockstep: true, Pressure: true,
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

// #9996: the Play tables of an Emperor run count a team's win as each of
// its seats', a general who already left included (CR 104.2c), against a
// null of one in the team count; and the report's footnote says Emperor.
func TestPlayTotalsCountAnEmperorTeamWin(t *testing.T) {
	seats := func(n int) []SeatResult {
		out := make([]SeatResult, n)
		for p := range out {
			out[p] = SeatResult{Position: p, Spec: SeatSpec{Tier: tiers.Heuristic}}
		}
		return out
	}
	t.Run("two teams of three", func(t *testing.T) {
		games := []GameResult{
			// Team 2 won; its general in chair 5 had left before the end.
			{Seats: seats(6), TeamSize: 3, Winner: -1, Winners: []int{3, 4}},
			{Seats: seats(6), TeamSize: 3, Winner: -1, Winners: []int{0, 1, 2}},
			{Seats: seats(6), TeamSize: 3, Winner: -1},
		}
		acc := newRunAcc(6)
		acc.emperor(2)
		for _, g := range games {
			acc.add(g)
		}
		var s Summary
		acc.fill(&s, 6)
		h := string(tiers.Heuristic)
		if got := s.PerPolicy[h]; got.Games != 18 || got.Wins != 6 || got.Losses != 6 || got.Draws != 6 || got.Decided != 12 || got.Null != 0.5 {
			t.Errorf("Emperor totals = games %d wins %d losses %d draws %d decided %d null %v",
				got.Games, got.Wins, got.Losses, got.Draws, got.Decided, got.Null)
		}
		for _, c := range s.PerContestant {
			if c.Decided != 12 || c.Null != 0.5 {
				t.Errorf("contestant %s/%s: decided %d null %v", c.Policy, c.Deck, c.Decided, c.Null)
			}
		}
		s.Config = ConfigSummary{Emperor: true}
		s.Teams = s.Teams.add(games[0])
		md := s.Markdown()
		if !strings.Contains(md, emperorPlayFootnote) || strings.Contains(md, teamPlayFootnote) {
			t.Errorf("an Emperor report's Play footnote is not the Emperor one:\n%s", md)
		}
	})
	t.Run("three teams of three", func(t *testing.T) {
		acc := newRunAcc(9)
		acc.emperor(3)
		acc.add(GameResult{Seats: seats(9), TeamSize: 3, Winner: -1, Winners: []int{6, 7, 8}})
		var s Summary
		acc.fill(&s, 9)
		got := s.PerPolicy[string(tiers.Heuristic)]
		if got.Wins != 3 || got.Losses != 6 || got.Draws != 0 || math.Abs(got.Null-1.0/3) > 1e-9 {
			t.Errorf("3-team Emperor totals = wins %d losses %d draws %d null %v", got.Wins, got.Losses, got.Draws, got.Null)
		}
	})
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

// #10113: a change of targets another player chose is that player's
// aim. On 2HG table 2hg-06 (seed 16510600, round 7) an opponent's
// Deflecting Swat turned heuristic2's Terminate on its teammate's Savvy
// Trader, and TeamFire read it as heuristic2's targeted removal of its
// teammate. The Terminate's controller still destroyed it (Removed), but
// the aim (Targeted, RemovedTargeted) is the Swat's caster's.
func TestPressureChargesARedirectToItsChooser(t *testing.T) {
	g := game.NewGame()
	for _, name := range []string{"A", "B", "C"} {
		if _, err := g.AddPlayer(name, []game.Card{game.NewCard("basic-filler", uuid.Nil)}); err != nil {
			t.Fatal(err)
		}
	}
	a, b, c := g.Seats[0], g.Seats[1], g.Seats[2]
	aimed, moved := uuid.New(), uuid.New()
	c.Graveyard.Cards = append(c.Graveyard.Cards, game.Card{InstanceID: aimed, Owner: c.ID})
	b.Graveyard.Cards = append(b.Graveyard.Cards, game.Card{InstanceID: moved, Owner: b.ID})
	terminate := uuid.New()
	g.Events = []game.Event{
		{Kind: game.EventTurnBegan, Amount: 1},
		{Kind: game.EventBecomesTarget, Actor: a.ID, StackItemID: terminate, Target: aimed},
		{Kind: game.EventBecomesTarget, Actor: a.ID, StackItemID: terminate, Target: moved, TargetChooser: c.ID},
		{Kind: game.EventZoneMove, CardID: moved, OldZone: game.ZoneBattlefield, NewZone: game.ZoneGraveyard,
			LeaveCause: game.LeaveCauseDestroy, LeaveController: a.ID},
	}
	tr := newPressureWatch([]uuid.UUID{a.ID, b.ID, c.ID}).report(g).Turns[0]
	if tr.Targeted[0][2] != 1 || tr.Targeted[0][1] != 0 || tr.Targeted[2][1] != 1 {
		t.Errorf("Targeted %v; want A at C once, C (the chooser) at B once, A at B never", tr.Targeted)
	}
	if tr.Removed[0][1] != 1 || tr.RemovedTargeted[0][1] != 0 {
		t.Errorf("Removed[0][1] %d, RemovedTargeted[0][1] %d; want 1 and 0: A's spell destroyed it where C aimed it", tr.Removed[0][1], tr.RemovedTargeted[0][1])
	}
}

// #10113: damage is charged to the player who controlled its source
// when it was dealt. On Emperor table emp-02 (seed 16520200, round 7) an
// opponent attacked with Alexios, Deimos of Kosmos, which changes hands
// each upkeep, and its 8 damage was read as Alexios's owner hitting its
// own teammate.
func TestPressureChargesDamageToTheSourcesController(t *testing.T) {
	g := game.NewGame()
	for _, name := range []string{"A", "B", "C"} {
		if _, err := g.AddPlayer(name, []game.Card{game.NewCard("basic-filler", uuid.Nil)}); err != nil {
			t.Fatal(err)
		}
	}
	a, b, c := g.Seats[0], g.Seats[1], g.Seats[2]
	alexios := uuid.New()
	a.Graveyard.Cards = append(a.Graveyard.Cards, game.Card{InstanceID: alexios, Owner: a.ID})
	g.Events = []game.Event{
		{Kind: game.EventTurnBegan, Amount: 1},
		{Kind: game.EventControlChanged, Actor: c.ID, Target: a.ID, CardID: alexios},
		{Kind: game.EventDealDamage, Source: alexios, Target: b.ID, Amount: 8},
	}
	tr := newPressureWatch([]uuid.UUID{a.ID, b.ID, c.ID}).report(g).Turns[0]
	if tr.Damage[0][1] != 0 || tr.Damage[2][1] != 8 {
		t.Errorf("Damage %v; want C (its controller) at B 8, A (its owner) at B 0", tr.Damage)
	}
}

// #9048: a permanent that entered the battlefield under another
// player's control (Rise of the Dark Realms puts every graveyard's
// creatures onto the battlefield under its caster's) is charged to the
// player who controlled it when it was targeted and removed, not to its
// owner. On curated table 1, seed 8526, an emperor's Feed the Swarm at
// a Courser of Kruphix its opponent had taken was read as removal aimed
// at the teammate who owned it.
func TestPressureChargesAnEntryToItsController(t *testing.T) {
	g := game.NewGame()
	for _, name := range []string{"A", "B", "C"} {
		if _, err := g.AddPlayer(name, []game.Card{game.NewCard("basic-filler", uuid.Nil)}); err != nil {
			t.Fatal(err)
		}
	}
	a, b, c := g.Seats[0], g.Seats[1], g.Seats[2]
	courser := uuid.New()
	b.Graveyard.Cards = append(b.Graveyard.Cards, game.Card{InstanceID: courser, Owner: b.ID})
	g.Events = []game.Event{
		{Kind: game.EventTurnBegan, Amount: 1},
		// B casts it, and it dies.
		{Kind: game.EventZoneMove, Actor: b.ID, CardID: courser, OldZone: game.ZoneStack, NewZone: game.ZoneBattlefield},
		{Kind: game.EventZoneMove, CardID: courser, OldZone: game.ZoneBattlefield, NewZone: game.ZoneGraveyard,
			LeaveCause: game.LeaveCauseDestroy, LeaveController: c.ID},
		// C's Rise of the Dark Realms returns it under C's control.
		{Kind: game.EventZoneMove, Actor: c.ID, CardID: courser, OldZone: game.ZoneGraveyard, NewZone: game.ZoneBattlefield},
		// A aims a removal spell at it.
		{Kind: game.EventBecomesTarget, Actor: a.ID, Target: courser},
		{Kind: game.EventZoneMove, CardID: courser, OldZone: game.ZoneBattlefield, NewZone: game.ZoneGraveyard,
			LeaveCause: game.LeaveCauseDestroy, LeaveController: a.ID},
	}
	rep := newPressureWatch([]uuid.UUID{a.ID, b.ID, c.ID}).report(g)
	if len(rep.Turns) != 1 {
		t.Fatalf("turns %+v", rep.Turns)
	}
	tr := rep.Turns[0]
	if tr.Removed[0][1] != 0 || tr.RemovedTargeted[0][1] != 0 || tr.Targeted[0][1] != 0 {
		t.Errorf("A at B (the owner): removed %d, aimed %d, targeted %d; want 0, 0, 0",
			tr.Removed[0][1], tr.RemovedTargeted[0][1], tr.Targeted[0][1])
	}
	if tr.Removed[0][2] != 1 || tr.RemovedTargeted[0][2] != 1 || tr.Targeted[0][2] != 1 {
		t.Errorf("A at C (the controller): removed %d, aimed %d, targeted %d; want 1, 1, 1",
			tr.Removed[0][2], tr.RemovedTargeted[0][2], tr.Targeted[0][2])
	}
	// The first death was C's effect on B's own permanent.
	if tr.Removed[2][1] != 1 {
		t.Errorf("C at B: removed %d, want 1", tr.Removed[2][1])
	}
}

// #9048: an Emperor team's win is tallied under the whole team, whichever
// of its players survived (a general who loses leaves alone, CR 809.5b).
func TestEmperorTeamWinIsTalliedUnderTheWholeTeam(t *testing.T) {
	seats := func() []SeatResult {
		out := make([]SeatResult, 6)
		for p := range out {
			spec := SeatSpec{Tier: tiers.Heuristic}
			if p >= 3 {
				spec.Variant = "without:EmperorAware"
			}
			out[p] = SeatResult{Position: p, Spec: spec}
		}
		return out
	}
	var ts *TeamSummary
	for _, ws := range [][]int{{0, 1, 2}, {1}, {1, 2}, {4, 5}} {
		ts = ts.add(GameResult{Seats: seats(), Winner: -1, Winners: ws, TeamSize: 3})
	}
	a := "heuristic + heuristic + heuristic"
	b := "heuristic-without:EmperorAware + heuristic-without:EmperorAware + heuristic-without:EmperorAware"
	if len(ts.Wins) != 2 || ts.Wins[a] != 3 || ts.Wins[b] != 1 {
		t.Errorf("wins %v; want %q 3 and %q 1", ts.Wins, a, b)
	}
}

// #9913: at a Two-Headed Giant table (seed 28910302) a Nissa, Who Shakes
// the World that Gonti's player cast from its owner's library was
// attacked by its owner's team, and the pressure record charged those
// attacks to the owner: one at itself and two at its teammate, which
// the report read as teammate fire. An attack at a permanent counts for
// the player who controls it. A stolen creature's attack counts for the
// player who declared it, its controller, at its owner's opponents.
func TestPressureChargesAnAttackToTheControllers(t *testing.T) {
	g := game.NewGame()
	for _, name := range []string{"A", "B", "C", "D"} {
		if _, err := g.AddPlayer(name, []game.Card{game.NewCard("basic-filler", uuid.Nil)}); err != nil {
			t.Fatal(err)
		}
	}
	a, b, c, d := g.Seats[0], g.Seats[1], g.Seats[2], g.Seats[3]
	nissa, crew, bear := uuid.New(), uuid.New(), uuid.New()
	// By the end Nissa is back in its owner's graveyard and the crew is
	// gone, so neither zone names who controlled them.
	a.Graveyard.Cards = append(a.Graveyard.Cards, game.Card{InstanceID: nissa, Owner: a.ID})
	a.Graveyard.Cards = append(a.Graveyard.Cards, game.Card{InstanceID: crew, Owner: a.ID})
	g.Events = []game.Event{
		{Kind: game.EventTurnBegan, Amount: 1},
		// D cast A's Nissa.
		{Kind: game.EventZoneMove, Actor: d.ID, CardID: nissa, OldZone: game.ZoneStack, NewZone: game.ZoneBattlefield},
		// A cast its own Crew; D took it.
		{Kind: game.EventZoneMove, Actor: a.ID, CardID: crew, OldZone: game.ZoneStack, NewZone: game.ZoneBattlefield},
		{Kind: game.EventControlChanged, Actor: d.ID, Target: a.ID, CardID: crew},
		{Kind: game.EventTurnBegan, Amount: 2},
		// A and B attack Nissa.
		{Kind: game.EventAttack, Actor: a.ID, CardID: uuid.New(), Target: nissa},
		{Kind: game.EventAttack, Actor: b.ID, CardID: uuid.New(), Target: nissa},
		{Kind: game.EventAttack, Actor: b.ID, CardID: uuid.New(), Target: nissa},
		{Kind: game.EventZoneMove, CardID: nissa, OldZone: game.ZoneBattlefield, NewZone: game.ZoneGraveyard},
		{Kind: game.EventTurnBegan, Amount: 3},
		// D attacks B with the stolen crew, and C attacks A with its own.
		{Kind: game.EventAttack, Actor: d.ID, CardID: crew, Target: b.ID},
		{Kind: game.EventAttack, Actor: c.ID, CardID: bear, Target: a.ID},
	}
	rep := newPressureWatch([]uuid.UUID{a.ID, b.ID, c.ID, d.ID}).report(g)
	if len(rep.Turns) != 2 {
		t.Fatalf("turns %+v", rep.Turns)
	}
	want := func(tr PressureTurn, w [][]int) {
		t.Helper()
		for s := range w {
			for v := range w[s] {
				if tr.Attacks[s][v] != w[s][v] {
					t.Errorf("turn %d: Attacks = %v, want %v", tr.Seq, tr.Attacks, w)
					return
				}
			}
		}
	}
	want(rep.Turns[0], [][]int{{0, 0, 0, 1}, {0, 0, 0, 2}, {0, 0, 0, 0}, {0, 0, 0, 0}})
	want(rep.Turns[1], [][]int{{0, 0, 0, 0}, {0, 0, 0, 0}, {1, 0, 0, 0}, {0, 1, 0, 0}})
	if rep.Unattributed != 0 {
		t.Errorf("unattributed %d (%v), want 0", rep.Unattributed, rep.Unnamed)
	}
}

// #9913: a battle is attacked at its protector (CR 310.8), not at its
// controller, who is often the player attacking it (a Siege). One gone by
// the end of the game names no protector, so its attack is unattributed
// rather than an attack at the attacker itself.
func TestPressureChargesAnAttackAtABattleToItsProtector(t *testing.T) {
	g := game.NewGame()
	for _, name := range []string{"A", "B", "C"} {
		if _, err := g.AddPlayer(name, []game.Card{game.NewCard("basic-filler", uuid.Nil)}); err != nil {
			t.Fatal(err)
		}
	}
	a, c := g.Seats[0], g.Seats[2]
	siege, gone := uuid.New(), uuid.New()
	g.Battlefield.Cards = append(g.Battlefield.Cards, game.Card{InstanceID: siege, Owner: a.ID, Controller: a.ID, ProtectorPlayerID: c.ID})
	a.Graveyard.Cards = append(a.Graveyard.Cards, game.Card{InstanceID: gone, Owner: a.ID})
	g.Events = []game.Event{
		{Kind: game.EventTurnBegan, Amount: 1},
		{Kind: game.EventZoneMove, Actor: a.ID, CardID: siege, OldZone: game.ZoneStack, NewZone: game.ZoneBattlefield},
		{Kind: game.EventZoneMove, Actor: a.ID, CardID: gone, OldZone: game.ZoneStack, NewZone: game.ZoneBattlefield},
		{Kind: game.EventAttack, Actor: a.ID, CardID: uuid.New(), Target: siege},
		{Kind: game.EventAttack, Actor: a.ID, CardID: uuid.New(), Target: gone},
	}
	rep := newPressureWatch([]uuid.UUID{a.ID, g.Seats[1].ID, c.ID}).report(g)
	if len(rep.Turns) != 1 {
		t.Fatalf("turns %+v", rep.Turns)
	}
	if got := rep.Turns[0].Attacks; got[0][2] != 1 || got[0][0] != 0 {
		t.Errorf("Attacks = %v, want one from A at C (the protector) and none at A", got)
	}
	if rep.Unattributed != 1 {
		t.Errorf("unattributed %d, want 1 (the battle gone by the end)", rep.Unattributed)
	}
}
