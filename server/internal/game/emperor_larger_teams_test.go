package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// emperor_larger_teams_test.go: CR 809.6's larger teams (ADR 0250 §12),
// one test per cited rule of the pinned CR (2026-09-25).

// newEmperorLayoutLobby seats every seat of a `teams` × `size` Emperor
// table with the option on.
func newEmperorLayoutLobby(t *testing.T, size, teams int) *Game {
	t.Helper()
	g := NewGame()
	on := true
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Emperor: &on, Casual: &on, EmperorTeamSize: &size, EmperorTeams: &teams}); err != nil {
		t.Fatalf("UpdateSettings %d×%d: %v", teams, size, err)
	}
	for i := range size * teams {
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), buildTestDeck(fmt.Sprintf("Commander %d", i+1))); err != nil {
			t.Fatalf("AddPlayer %d: %v", i+1, err)
		}
	}
	return g
}

func newEmperorLayoutGame(t *testing.T, size, teams int) *Game {
	t.Helper()
	g := newEmperorLayoutLobby(t, size, teams)
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start %d×%d: %v", teams, size, err)
	}
	keepAllFromStart(t, g)
	return g
}

// CR 809.6: "any number of equally sized teams". The table seats the
// layout's product, Start needs every seat, a team is three or more (CR
// 809.2 needs a middle seat and a general on each side), and the default
// layout is stored as zero so a snapshot stays byte-identical.
func TestEmperorLargerTeamsSeatTheLayout(t *testing.T) {
	g := newEmperorLayoutLobby(t, 4, 2)
	if got := g.SeatCap(); got != 8 {
		t.Errorf("two teams of four: SeatCap %d, want 8", got)
	}
	if _, err := g.AddPlayer("P9", buildTestDeck("C")); !errors.Is(err, ErrGameFull) {
		t.Errorf("ninth seat = %v, want ErrGameFull", err)
	}
	short := newEmperorLayoutLobby(t, 4, 2)
	short.Seats = short.Seats[:7]
	if err := short.Start(rand.New(rand.NewPCG(1, 2))); !errors.Is(err, ErrEmperorSeats) {
		t.Errorf("7 of 8 seats: Start = %v, want ErrEmperorSeats", err)
	}
	if got := newEmperorLayoutLobby(t, 3, 3).SeatCap(); got != 9 {
		t.Errorf("three teams of three: SeatCap %d, want 9", got)
	}

	on := true
	for _, bad := range []SettingsPatch{
		{Emperor: &on, EmperorTeamSize: new(2)},
		{Emperor: &on, EmperorTeamSize: new(6)},
		{Emperor: &on, EmperorTeams: new(1)},
		{Emperor: &on, EmperorTeams: new(4)},
		{Emperor: &on, EmperorTeamSize: new(4), EmperorTeams: new(3)}, // 12 seats
	} {
		if err := NewGame().UpdateSettings(uuid.Nil, bad); !errors.Is(err, ErrEmperorLayout) {
			t.Errorf("layout %v×%v = %v, want ErrEmperorLayout", deref(bad.EmperorTeams), deref(bad.EmperorTeamSize), err)
		}
	}

	d := NewGame()
	if err := d.UpdateSettings(uuid.Nil, SettingsPatch{Emperor: &on, EmperorTeamSize: new(3), EmperorTeams: new(2)}); err != nil {
		t.Fatal(err)
	}
	if d.Settings.EmperorTeamSize != 0 || d.Settings.EmperorTeams != 0 {
		t.Errorf("the default layout is stored as %+v, want zeros", d.Settings)
	}

	started := newEmperorLayoutGame(t, 4, 2)
	if err := started.UpdateSettings(uuid.Nil, SettingsPatch{EmperorTeamSize: new(3)}); !errors.Is(err, ErrEmperorLocked) {
		t.Errorf("a layout change after Start = %v, want ErrEmperorLocked", err)
	}
}

func deref(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

// CR 809.2: each team sits together, with its emperor in the middle of
// it; with an even team, the seat just left of the middle. CR 809.4: an
// emperor takes the first turn.
func TestEmperorLargerTeamsSitTogether(t *testing.T) {
	for _, c := range []struct {
		size, teams int
		teamsOf     []int
		emperors    []int
	}{
		{4, 2, []int{1, 1, 1, 1, 2, 2, 2, 2}, []int{1, 5}},
		{5, 2, []int{1, 1, 1, 1, 1, 2, 2, 2, 2, 2}, []int{2, 7}},
		{3, 3, []int{1, 1, 1, 2, 2, 2, 3, 3, 3}, []int{1, 4, 7}},
	} {
		g := newEmperorLayoutGame(t, c.size, c.teams)
		var teams, emperors []int
		for i, p := range g.Seats {
			teams = append(teams, p.Team)
			if g.IsEmperorLocked(p) {
				emperors = append(emperors, i)
			}
		}
		if !slices.Equal(teams, c.teamsOf) || !slices.Equal(emperors, c.emperors) {
			t.Errorf("%d×%d: teams %v emperors %v, want %v and %v", c.teams, c.size, teams, emperors, c.teamsOf, c.emperors)
		}
		if !slices.Contains(c.emperors, g.StartingSeat) {
			t.Errorf("%d×%d: seat %d took the first turn, not an emperor (CR 809.4)", c.teams, c.size, g.StartingSeat)
		}
	}
}

// CR 809.6a: each general's range is the least that reaches one general
// of an opposing team, each emperor's the least that reaches two, and no
// emperor begins within another emperor's range. For teams of three the
// rule gives CR 809.3a's 1 and 2.
func TestEmperorLargerTeamsRangeIsTheMinimumNumber(t *testing.T) {
	for _, c := range []struct {
		size, teams int
		ranges      []int
	}{
		// G E G | G E G: 809.3a's ranges.
		{3, 2, []int{1, 2, 1, 1, 2, 1}},
		// G E G G | G E G G. Seat 0 sits beside seat 7, seat 3 beside
		// seat 4, but seat 2's nearest opposing general is seat 4, two
		// away. Seat 1's second opposing general is three away (seats
		// 7 and 4, or 6).
		{4, 2, []int{1, 3, 2, 1, 1, 3, 2, 1}},
		// G G E G G | G G E G G. Seat 1's nearest opposing general is
		// seat 9, two away; seat 2's two nearest are seats 9 and 5,
		// three away each.
		{5, 2, []int{1, 2, 3, 2, 1, 1, 2, 3, 2, 1}},
		// G E G | G E G | G E G: every general has one beside it.
		{3, 3, []int{1, 2, 1, 1, 2, 1, 1, 2, 1}},
	} {
		g := newEmperorLayoutGame(t, c.size, c.teams)
		var got []int
		for _, p := range g.Seats {
			got = append(got, g.RangeOfInfluenceLocked(p))
		}
		if !slices.Equal(got, c.ranges) {
			t.Errorf("%d×%d: ranges %v, want %v", c.teams, c.size, got, c.ranges)
		}
		for a, pa := range g.Seats {
			for b, pb := range g.Seats {
				if a != b && g.IsEmperorLocked(pa) && g.IsEmperorLocked(pb) && g.WithinInfluenceLocked(pa.ID, pb.ID) {
					t.Errorf("%d×%d: emperor %d begins within emperor %d's range", c.teams, c.size, b, a)
				}
			}
		}
	}
}

// CR 801.4 and 809.3c at a larger table: the range is the 809.6a number,
// and attacking stays next door whatever the range.
func TestEmperorLargerTeamsReachAndAttack(t *testing.T) {
	g := newEmperorLayoutGame(t, 4, 2)
	reach := func(from int) []int {
		var out []int
		for i, p := range g.Seats {
			if g.WithinInfluenceLocked(g.Seats[from].ID, p.ID) {
				out = append(out, i)
			}
		}
		return out
	}
	// Emperor seat 1, range 3: seats 6, 7, 0, 1, 2, 3, 4, never seat 5.
	if got, want := reach(1), []int{0, 1, 2, 3, 4, 6, 7}; !slices.Equal(got, want) {
		t.Errorf("emperor seat 1 reaches %v, want %v", got, want)
	}
	// General seat 2, range 2: seats 0..4.
	if got, want := reach(2), []int{0, 1, 2, 3, 4}; !slices.Equal(got, want) {
		t.Errorf("general seat 2 reaches %v, want %v", got, want)
	}
	attacks := func(from int) []string {
		var out []string
		g.WithWriteLock(func() { out = g.AttackNeighbourIDsLocked(g.Seats[from]) })
		return out
	}
	if got := attacks(1); len(got) != 0 {
		t.Errorf("emperor seat 1 may attack %v; its neighbours are teammates", got)
	}
	if got := attacks(2); len(got) != 0 {
		t.Errorf("general seat 2 may attack %v; its neighbours are teammates (CR 809.3c)", got)
	}
	if got, want := attacks(3), []string{g.Seats[4].ID.String()}; !slices.Equal(got, want) {
		t.Errorf("general seat 3 may attack %v, want seat 4 only", got)
	}
}

// CR 809.5b at a larger table: a team loses with its emperor, every
// general of it at once.
func TestEmperorLargerTeamLosesWithItsEmperor(t *testing.T) {
	g := newEmperorLayoutGame(t, 4, 2)
	teamDamage(t, g, g.Seats[5], 40)
	for i, p := range g.Seats {
		if out := i >= 4; p.Eliminated != out {
			t.Errorf("seat %d eliminated %v, want %v", i, p.Eliminated, out)
		}
	}
	if g.State != StateEnded || g.Outcome == nil {
		t.Fatalf("state %s, want ended", g.State)
	}
	if got := g.Outcome.WinnerSeatList(); !slices.Equal(got, []int{0, 1, 2, 3}) {
		t.Errorf("winners %v, want team 1's four seats", got)
	}
}

// ADR 0250 §12, #522: the layout is an additive pair of settings, so a
// larger table survives a snapshot and a clone with its teams, emperors
// and ranges, and a default table's snapshot carries neither key.
func TestEmperorLargerTeamsSurviveASnapshot(t *testing.T) {
	g := newEmperorLayoutGame(t, 4, 2)
	state := func(g *Game) string {
		var teams, ranges []int
		var emperors []bool
		for _, p := range g.Seats {
			teams = append(teams, p.Team)
			ranges = append(ranges, g.RangeOfInfluenceLocked(p))
			emperors = append(emperors, g.IsEmperorLocked(p))
		}
		return fmt.Sprintf("%v %v %v %d", teams, ranges, emperors, g.SeatCap())
	}
	want := state(g)
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"emperorTeamSize":4`) || strings.Contains(string(raw), `"emperorTeams"`) {
		t.Errorf("the snapshot's layout keys are wrong: want emperorTeamSize 4 and no emperorTeams (the default)")
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.Restore()
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if got := state(r); got != want {
		t.Errorf("restored %s, want %s", got, want)
	}
	if got := state(g.Clone()); got != want {
		t.Errorf("cloned %s, want %s", got, want)
	}
	def, err := json.Marshal(newEmperorGame(t).CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"emperorTeamSize"`, `"emperorTeams"`} {
		if strings.Contains(string(def), key) {
			t.Errorf("a two-teams-of-three snapshot carries %s", key)
		}
	}
}

// ADR 0250 §12, the owner's decision on #8523 (2026-12-27): the larger
// Emperor tables are offered on Casual tables only. A layout other than
// two teams of three is refused without Casual, and Casual can't be
// turned off under one; two teams of three needs neither.
func TestEmperorLargerTeamsNeedACasualTable(t *testing.T) {
	on, off := true, false
	g := NewGame()
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Emperor: &on, EmperorTeamSize: new(4)}); !errors.Is(err, ErrEmperorLayoutCasual) {
		t.Fatalf("two teams of four off a Casual table: err = %v, want ErrEmperorLayoutCasual", err)
	}
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Emperor: &on, EmperorTeamSize: new(3), EmperorTeams: new(2)}); err != nil {
		t.Fatalf("two teams of three off a Casual table: %v", err)
	}
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Casual: &on, EmperorTeams: new(3)}); err != nil {
		t.Fatalf("three teams of three at a Casual table: %v", err)
	}
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Casual: &off}); !errors.Is(err, ErrEmperorLayoutCasual) {
		t.Fatalf("Casual off under three teams: err = %v, want ErrEmperorLayoutCasual", err)
	}
	if s := g.TableSettingsSnapshot(); !s.Casual || s.EffectiveEmperorTeams() != 3 {
		t.Fatalf("a refused patch changed the settings: %+v", s)
	}
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Casual: &off, EmperorTeams: new(2)}); err != nil {
		t.Fatalf("back to two teams of three with Casual off: %v", err)
	}
}
