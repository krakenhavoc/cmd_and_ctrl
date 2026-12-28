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

// emperor_test.go: the Emperor variant (ADR 0250), one test per cited
// rule of the pinned CR (2026-09-25).

// newEmperorLobby seats `seats` players with the option on.
func newEmperorLobby(t *testing.T, seats int) *Game {
	t.Helper()
	g := NewGame()
	on := true
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Emperor: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	for i := range seats {
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), buildTestDeck(fmt.Sprintf("Commander %d", i+1))); err != nil {
			t.Fatalf("AddPlayer %d: %v", i+1, err)
		}
	}
	return g
}

// newEmperorGame is a started six-seat Emperor game with every hand kept.
func newEmperorGame(t *testing.T) *Game {
	t.Helper()
	g := newEmperorLobby(t, EmperorSeats)
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	keepAllFromStart(t, g)
	return g
}

// CR 809.1: two teams of three. The table seats six only with the option
// on, Start refuses any other count, and the option can't sit beside
// another variant that seats the table or in a two-seat format.
func TestEmperorStartRefusals(t *testing.T) {
	g := newEmperorLobby(t, 5)
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); !errors.Is(err, ErrEmperorSeats) {
		t.Errorf("5 seats: Start = %v, want ErrEmperorSeats", err)
	}
	if g.State != StateLobby {
		t.Errorf("a refused Start moved the table to %s", g.State)
	}
	off := false
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Emperor: &off}); !errors.Is(err, ErrFormatSeats) {
		t.Errorf("turning Emperor off with five seated = %v, want ErrFormatSeats", err)
	}
	if _, err := g.AddPlayer("P6", buildTestDeck("Commander 6")); err != nil {
		t.Fatalf("sixth seat: %v", err)
	}
	if _, err := g.AddPlayer("P7", buildTestDeck("Commander 7")); !errors.Is(err, ErrGameFull) {
		t.Errorf("seventh seat = %v, want ErrGameFull", err)
	}
	if got := g.SeatCap(); got != EmperorSeats {
		t.Errorf("SeatCap %d, want %d", got, EmperorSeats)
	}

	// Without the option a Commander table still stops at four.
	ffa := NewGame()
	for i := range MaxPlayers {
		if _, err := ffa.AddPlayer(fmt.Sprintf("Q%d", i), buildTestDeck("C")); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ffa.AddPlayer("Q5", buildTestDeck("C")); !errors.Is(err, ErrGameFull) {
		t.Errorf("fifth seat without Emperor = %v, want ErrGameFull", err)
	}

	on := true
	for name, patch := range map[string]SettingsPatch{
		"two-headed giant": {TwoHeadedGiant: &on},
		"archenemy":        {Archenemy: new(1)},
	} {
		g := newEmperorLobby(t, EmperorSeats)
		err := g.UpdateSettings(uuid.Nil, patch)
		if patch.TwoHeadedGiant != nil {
			if !errors.Is(err, ErrEmperorVariant) {
				t.Errorf("turning on %s = %v, want ErrEmperorVariant", name, err)
			}
			// A table saved with both on (#9355) is refused at Start.
			g.Settings.TwoHeadedGiant = true
		} else if err != nil {
			t.Fatal(err)
		}
		if err := g.Start(rand.New(rand.NewPCG(1, 2))); !errors.Is(err, ErrEmperorVariant) {
			t.Errorf("with %s: Start = %v, want ErrEmperorVariant", name, err)
		}
	}

	std := NewGame()
	f := FormatStandard
	if err := std.UpdateSettings(uuid.Nil, SettingsPatch{Format: &f}); err != nil {
		t.Fatal(err)
	}
	if err := std.UpdateSettings(uuid.Nil, SettingsPatch{Emperor: &on}); !errors.Is(err, ErrEmperorFormat) {
		t.Errorf("Emperor at a Standard table = %v, want ErrEmperorFormat", err)
	}
}

// CR 809.2: each team sits together with its emperor in the middle. CR
// 809.7: nothing is shared, so each player keeps their own life total.
func TestEmperorTeamsAndSeating(t *testing.T) {
	g := newEmperorGame(t)
	var teams []int
	var emperors []int
	for i, p := range g.Seats {
		teams = append(teams, p.Team)
		if g.IsEmperorLocked(p) {
			emperors = append(emperors, i)
		}
		if p.Life != StartingLife {
			t.Errorf("seat %d life %d, want its own %d", i, p.Life, StartingLife)
		}
	}
	if want := []int{1, 1, 1, 2, 2, 2}; !slices.Equal(teams, want) {
		t.Errorf("teams %v, want %v", teams, want)
	}
	if want := []int{1, 4}; !slices.Equal(emperors, want) {
		t.Errorf("emperors on seats %v, want %v", emperors, want)
	}
	if len(g.Teams) != 0 {
		t.Errorf("an Emperor table has shared team totals %+v", g.Teams)
	}
	if !g.AreTeammates(g.Seats[0].ID, g.Seats[2].ID) || g.IsOpponent(g.Seats[0].ID, g.Seats[1].ID) || !g.IsOpponent(g.Seats[2].ID, g.Seats[3].ID) {
		t.Error("CR 102.3: a team's three players are teammates and the other team's are opponents")
	}
	teamDamage(t, g, g.Seats[0], 5)
	if got := lives(g); !slices.Equal(got, []int{35, 40, 40, 40, 40, 40}) {
		t.Errorf("after 5 to seat 0: %v, want only seat 0 lower", got)
	}
}

// CR 809.3a, 801.2, 801.2b: an emperor's range of influence is 2 and a
// general's 1, and every player is within their own.
func TestEmperorRangesOfInfluence(t *testing.T) {
	g := newEmperorGame(t)
	reach := func(from int) []int {
		var out []int
		for i, p := range g.Seats {
			if g.WithinInfluenceLocked(g.Seats[from].ID, p.ID) {
				out = append(out, i)
			}
		}
		return out
	}
	cases := map[int][]int{
		0: {0, 1, 5},       // a general: one seat each way
		1: {0, 1, 2, 3, 5}, // an emperor: two each way, never seat 4
		2: {1, 2, 3},
		4: {0, 2, 3, 4, 5},
	}
	for seat, want := range cases {
		if got := reach(seat); !slices.Equal(got, want) {
			t.Errorf("seat %d reaches %v, want %v", seat, got, want)
		}
	}
	if r := g.RangeOfInfluenceLocked(g.Seats[1]); r != EmperorRangeOfInfluence {
		t.Errorf("emperor range %d", r)
	}
	if r := g.RangeOfInfluenceLocked(g.Seats[3]); r != GeneralRangeOfInfluence {
		t.Errorf("general range %d", r)
	}
	ffa := newFourPlayerActiveGame(t)
	if ffa.RangeOfInfluenceLocked(ffa.Seats[0]) != 0 || !ffa.WithinInfluenceLocked(ffa.Seats[0].ID, ffa.Seats[2].ID) {
		t.Error("a free-for-all table has no limited range")
	}
}

// CR 801.4: a player, or an object controlled by a player, outside the
// range of influence of a spell's or ability's controller can't be its
// target.
func TestEmperorTargetsOnlyWithinRange(t *testing.T) {
	g := newEmperorGame(t)
	src := TargetSource{Controller: g.Seats[1].ID}
	if g.canPlayerBeTargetedByLocked(g.Seats[4], src) {
		t.Error("the emperor on seat 1 can target the other emperor, three seats away")
	}
	if !g.canPlayerBeTargetedByLocked(g.Seats[3], src) {
		t.Error("the emperor on seat 1 can't target the general on seat 3, two seats away")
	}
	var far, near uuid.UUID
	g.WithWriteLock(func() {
		far = pushReadyAttackerForTest(g, g.Seats[4].ID, "Far Bear", 2)
		near = pushReadyAttackerForTest(g, g.Seats[3].ID, "Near Bear", 2)
	})
	spec := &TargetSpec{Zones: []ZoneKind{ZoneBattlefield}, Players: true}
	if g.targetLegalLocked(src, spec, TargetRef{Kind: TargetCard, ID: far}) {
		t.Error("a creature the far emperor controls is a legal target")
	}
	if !g.targetLegalLocked(src, spec, TargetRef{Kind: TargetCard, ID: near}) {
		t.Error("a creature the near general controls is not a legal target")
	}
	general := TargetSource{Controller: g.Seats[0].ID}
	if g.targetLegalLocked(general, spec, TargetRef{Kind: TargetPlayer, ID: g.Seats[4].ID}) || !g.targetLegalLocked(general, spec, TargetRef{Kind: TargetPlayer, ID: g.Seats[5].ID}) {
		t.Error("the general on seat 0 should reach seat 5 and not seat 4")
	}
}

// CR 809.3c (and 801.3): a player can attack only an opponent seated
// immediately next to them, so an emperor between two generals can't
// attack at all, and a general attacks the general beside them.
func TestEmperorAttacksOnlyNextDoor(t *testing.T) {
	g := newEmperorGame(t)
	targets := func(seat int) []int {
		var out []int
		for _, tr := range g.AttackTargetsForEffect(g.Seats[seat].ID) {
			if tr.Kind == AttackTargetPlayer {
				out = append(out, g.playerByIDLocked(tr.ID).Seat)
			}
		}
		return out
	}
	for seat, want := range map[int][]int{0: {5}, 1: nil, 2: {3}, 3: {2}, 4: nil, 5: {0}} {
		if got := targets(seat); !slices.Equal(got, want) {
			t.Errorf("seat %d may attack %v, want %v", seat, got, want)
		}
	}
	if err := g.canAttackTargetLocked(g.Seats[1].ID, g.Seats[3].ID); !errors.Is(err, ErrIllegalAttackTarget) {
		t.Errorf("the emperor attacking a general two seats away = %v, want ErrIllegalAttackTarget", err)
	}
	if err := g.canAttackTargetLocked(g.Seats[0].ID, g.Seats[1].ID); !errors.Is(err, ErrIllegalAttackTarget) {
		t.Errorf("a general attacking their own emperor = %v, want ErrIllegalAttackTarget", err)
	}
}

// CR 801.2c: who is within range is fixed as each turn begins. A general
// who leaves mid-turn still stands between the emperor and the next seat
// until the next turn begins; from then the emperor sits next to the
// opposing general (CR 809.3c).
func TestEmperorRangeIsFixedAsEachTurnBegins(t *testing.T) {
	g := newEmperorGame(t)
	if err := g.Concede(g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	if g.State != StateActive {
		t.Fatalf("a general's concession ended the game (%s)", g.State)
	}
	if err := g.canAttackTargetLocked(g.Seats[1].ID, g.Seats[3].ID); err == nil {
		t.Error("the emperor may attack seat 3 in the turn its general left")
	}
	for g.State == StateActive && g.Turn.Seq < 4 {
		passTurnT(t, g)
	}
	if err := g.canAttackTargetLocked(g.Seats[1].ID, g.Seats[3].ID); err != nil {
		t.Errorf("a later turn: the emperor attacking seat 3, now next to them = %v", err)
	}
	if !g.WithinInfluenceLocked(g.Seats[1].ID, g.Seats[4].ID) {
		t.Error("a later turn: the other emperor, now two seats away, is out of range")
	}
}

// CR 809.4: an emperor takes the first turn, and turn order goes to the
// left. CR 103.8c: in this multiplayer game nobody skips the first draw.
func TestEmperorGoesFirstAndTurnsGoLeft(t *testing.T) {
	starts := map[int]bool{}
	for seed := range uint64(12) {
		// The lobby starts a table with the opening roll (ADR 0121).
		g := newEmperorLobby(t, EmperorSeats)
		if err := g.StartWithFirstPlayerRoll(rand.New(rand.NewPCG(seed+1, 2))); err != nil {
			t.Fatalf("seed %d: StartWithFirstPlayerRoll: %v", seed, err)
		}
		if g.StartingSeat != 1 && g.StartingSeat != 4 {
			t.Fatalf("seed %d: the first turn is seat %d's, not an emperor's", seed, g.StartingSeat)
		}
		starts[g.StartingSeat] = true
	}
	if len(starts) != 2 {
		t.Errorf("12 seeds always started on %v; the emperor should be random", starts)
	}
	g := newEmperorGame(t)
	first := g.StartingSeat
	before := g.Seats[first].Hand.Size()
	advanceToStepOfSeat(t, g, first, StepPrecombatMain)
	if got := g.Seats[first].Hand.Size(); got != before+1 {
		t.Errorf("the starting emperor's hand %d → %d, want one draw (CR 103.8c)", before, got)
	}
	var seats []int
	for range 6 {
		passTurnT(t, g)
		seats = append(seats, g.Turn.ActiveSeat)
	}
	var want []int
	for i := 1; i <= 6; i++ {
		want = append(want, (first+i)%6)
	}
	if !slices.Equal(seats, want) {
		t.Errorf("turn order %v, want %v", seats, want)
	}
	for i, p := range g.Seats {
		if p.TurnsBegun != 1+boolInt(i == first) {
			t.Errorf("seat %d has begun %d turns: a teammate's turn is not theirs", i, p.TurnsBegun)
		}
	}
	g.WithWriteLock(func() {
		active := g.Turn.ActiveSeat
		mate := (active/3)*3 + (active+1)%3
		if g.IsActiveTeamPlayerLocked(g.Seats[mate].ID) {
			t.Error("a teammate of the active player is active (no shared turns)")
		}
	})
}

// CR 809.5b: a team loses when its emperor loses, and CR 809.5a: the
// other team wins with its emperor. Each player on it wins, a general who
// had already lost included (CR 104.2c, #9350).
func TestEmperorTeamLosesWithItsEmperor(t *testing.T) {
	g := newEmperorGame(t)
	if err := g.Concede(g.Seats[0].ID); err != nil {
		t.Fatal(err)
	}
	teamDamage(t, g, g.Seats[4], 40)
	for _, s := range []int{3, 4, 5} {
		if !g.Seats[s].Eliminated {
			t.Errorf("seat %d is still in after its emperor lost", s)
		}
	}
	if g.State != StateEnded || g.Outcome == nil {
		t.Fatalf("state %s, want ended", g.State)
	}
	if got := g.Outcome.WinnerSeatList(); !slices.Equal(got, []int{0, 1, 2}) {
		t.Errorf("winners %v, want seats 0, 1 and 2 (seat 0 conceded, and wins with the team)", got)
	}
}

// CR 809.5b read the other way: a general who loses leaves alone, and
// their team plays on.
func TestEmperorGeneralLosesAlone(t *testing.T) {
	g := newEmperorGame(t)
	teamDamage(t, g, g.Seats[3], 40)
	if !g.Seats[3].Eliminated {
		t.Fatal("the general at 0 life is still in")
	}
	for _, s := range []int{4, 5} {
		if g.Seats[s].Eliminated {
			t.Errorf("seat %d left with its general", s)
		}
	}
	if g.State != StateActive {
		t.Errorf("state %s, want the game to go on", g.State)
	}
}

// CR 809.7 and 802.4a: nothing is shared, so a teammate does not block
// for the attacked player, and one player's "can't lose" is their own.
func TestEmperorTeammatesDoNotShareCombatOrGates(t *testing.T) {
	g := newEmperorGame(t)
	var attacker, blocker uuid.UUID
	g.WithWriteLock(func() {
		attacker = pushReadyAttackerForTest(g, g.Seats[2].ID, "Attacker", 2)
		blocker = pushReadyAttackerForTest(g, g.Seats[4].ID, "Blocker", 2)
		a := findBattlefieldCard(g, attacker)
		a.AttackingTarget = g.Seats[3].ID
		if g.defendsAgainstLocked(a, g.Seats[4].ID) {
			t.Error("the emperor on seat 4 may block for the general on seat 3")
		}
		if r := g.blockDefenderRefusalLocked(a, findBattlefieldCard(g, blocker)); r.Reason == "" {
			t.Error("a teammate's block was accepted")
		}
		if len(g.sharedTeammatesLocked(g.Seats[4])) != 0 {
			t.Error("an Emperor team shares its game-end gates")
		}
	})
}

// The option and its team state survive a snapshot and a clone, and are
// additive (#522): only an Emperor table writes them.
func TestEmperorStateSurvivesASnapshotAndAClone(t *testing.T) {
	g := newEmperorGame(t)
	if err := g.Concede(g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	state := func(g *Game) string {
		var teams []int
		for _, p := range g.Seats {
			teams = append(teams, p.Team)
		}
		return fmt.Sprintf("%v %v %b %v", teams, g.Settings.Emperor, g.InfluenceSeats, g.canAttackTargetLocked(g.Seats[1].ID, g.Seats[3].ID) == nil)
	}
	want := state(g)
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"emperor":true`, `"influenceSeats":63`} {
		if !strings.Contains(string(raw), key) {
			t.Errorf("the snapshot has no %s", key)
		}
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
	ffa, err := json.Marshal(newFourPlayerActiveGame(t).CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"emperor"`, `"influenceSeats"`} {
		if strings.Contains(string(ffa), key) {
			t.Errorf("a free-for-all snapshot carries %s", key)
		}
	}
}

// #8605: the view's lists. InRangeIDsLocked is CR 801.2's range without
// the player themself, and AttackNeighbourIDsLocked CR 809.3c's adjacent
// opponents: none for an emperor between two generals, one for a general.
func TestEmperorViewLists(t *testing.T) {
	g := newEmperorGame(t)
	ids := func(seats ...int) []string {
		var out []string
		for _, s := range seats {
			out = append(out, g.Seats[s].ID.String())
		}
		return out
	}
	if got, want := g.InRangeIDsLocked(g.Seats[1]), ids(0, 2, 3, 5); !slices.Equal(got, want) {
		t.Errorf("emperor in range %v, want %v", got, want)
	}
	if got, want := g.InRangeIDsLocked(g.Seats[0]), ids(1, 5); !slices.Equal(got, want) {
		t.Errorf("general in range %v, want %v", got, want)
	}
	if got := g.AttackNeighbourIDsLocked(g.Seats[1]); len(got) != 0 {
		t.Errorf("an emperor may attack %v, want nobody", got)
	}
	if got, want := g.AttackNeighbourIDsLocked(g.Seats[2]), ids(3); !slices.Equal(got, want) {
		t.Errorf("general on seat 2 may attack %v, want %v", got, want)
	}
	ffa := newFourPlayerActiveGame(t)
	if ffa.InRangeIDsLocked(ffa.Seats[0]) != nil || ffa.AttackNeighbourIDsLocked(ffa.Seats[0]) != nil {
		t.Error("a free-for-all table lists a range")
	}
}

// CR 801.6: a player can't activate the activated abilities of an object
// outside their range of influence. An "any player may activate" row on
// an artifact the far emperor controls is out of the active emperor's
// reach; the same row on a general's artifact two seats away is not.
func TestEmperorActivatesOnlyWithinRange(t *testing.T) {
	g := newEmperorGame(t)
	advanceTo(t, g, StepPrecombatMain)
	a := g.Turn.ActiveSeat
	active := g.Seats[a]
	if !g.IsEmperorLocked(active) {
		t.Fatalf("seat %d is active, want an emperor (CR 809.4)", a)
	}
	var resolvedFor uuid.UUID
	stubAnyPlayerCard(t, &resolvedFor)
	far := pushGateCard(g, "Far Hourglass", "Artifact", anyPlayerOracle, g.Seats[(a+3)%6].ID)
	near := pushGateCard(g, "Near Hourglass", "Artifact", anyPlayerOracle, g.Seats[(a+2)%6].ID)
	active.ManaPool.AddMana(ManaToken{Color: "C"}, ManaToken{Color: "C"})
	if err := g.ActivateCatalogAbility(active.ID, far, 1, ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("the emperor activated an ability of the other emperor's artifact, three seats away")
	}
	if active.ManaPool.Total() != 2 {
		t.Fatal("a refused activation spent mana")
	}
	if err := g.ActivateCatalogAbility(active.ID, near, 1, ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("the emperor can't activate the row on a general's artifact two seats away: %v", err)
	}
	// Off the variant the same reach is open (the free-for-all reading).
	ffa := newFourPlayerActiveGame(t)
	c := ffa.findCardByIDLocked(pushGateCard(ffa, "Hourglass", "Artifact", anyPlayerOracle, ffa.Seats[2].ID))
	ab := ActivatedAbilitiesForCard(*c)[1]
	if !ffa.MayActivateForEffect(ffa.Seats[0].ID, *c, ZoneBattlefield, ab, AbilityOrigin{}) {
		t.Error("a free-for-all table refuses an any-player row across the table")
	}
}

// CR 801.14: if an effect states that a player wins the game, all of
// that player's opponents within their range of influence lose the game
// instead. A general's win (range 1) takes out the one opposing general
// beside them; an emperor's (range 2) both opposing generals, but not the
// other emperor, and the game goes on.
func TestEmperorWinMakesOpponentsInRangeLose(t *testing.T) {
	g := newEmperorGame(t)
	var ended bool
	var err error
	g.WithWriteLock(func() {
		ended, err = g.WinTheGameForEffect(g.Seats[2].ID, uuid.Nil)
	})
	if err != nil || ended {
		t.Fatalf("general's win: ended %v, err %v; want the game to go on", ended, err)
	}
	if !g.Seats[3].Eliminated {
		t.Error("the opposing general beside the winner is still in the game")
	}
	for _, s := range []int{0, 1, 2, 4, 5} {
		if g.Seats[s].Eliminated {
			t.Errorf("seat %d left the game on a general's win", s)
		}
	}
	if g.State != StateActive {
		t.Fatalf("the game ended (%s) on a general's win", g.State)
	}

	g = newEmperorGame(t)
	g.WithWriteLock(func() {
		ended, err = g.WinTheGameForEffect(g.Seats[1].ID, uuid.Nil)
	})
	if err != nil {
		t.Fatal(err)
	}
	if !g.Seats[3].Eliminated || !g.Seats[5].Eliminated {
		t.Error("an emperor's win left an opposing general in the game")
	}
	if g.Seats[4].Eliminated || g.State != StateActive {
		t.Error("an emperor's win reached the other emperor, three seats away")
	}

	// A free-for-all table still ends with the winner (CR 104.2b).
	ffa := newFourPlayerActiveGame(t)
	ffa.WithWriteLock(func() {
		ended, err = ffa.WinTheGameForEffect(ffa.Seats[0].ID, uuid.Nil)
	})
	if err != nil || !ended || ffa.Outcome == nil || ffa.Outcome.Winner != ffa.Seats[0].ID {
		t.Fatalf("free-for-all win: ended %v, err %v, outcome %+v", ended, err, ffa.Outcome)
	}
}

// CR 801.8: an Aura can't enchant an object or player outside its
// controller's range of influence, and one that is goes to its owner's
// graveyard as a state-based action. CR 801.9: an Equipment that equips
// an object out of range becomes unattached and stays on the
// battlefield. The general on seat 0 reaches seat 5, not seat 3.
func TestEmperorAttachmentsOutOfRange(t *testing.T) {
	g := newEmperorGame(t)
	me, far, near := g.Seats[0], g.Seats[3], g.Seats[5]
	farBear := pushAttachTestCard(g, far.ID, "Far Bear", "Creature — Bear")
	nearBear := pushAttachTestCard(g, near.ID, "Near Bear", "Creature — Bear")
	sword := pushAttachTestCard(g, me.ID, "Far Sword", "Artifact — Equipment")
	nearSword := pushAttachTestCard(g, me.ID, "Near Sword", "Artifact — Equipment")
	aura := pushAttachTestCard(g, me.ID, "Far Aura", "Enchantment — Aura")
	curse := pushAttachTestCard(g, me.ID, "Far Curse", "Enchantment — Aura Curse")
	g.WithWriteLock(func() {
		_ = g.AttachForEffect(sword, TargetRef{Kind: TargetCard, ID: farBear})
		_ = g.AttachForEffect(nearSword, TargetRef{Kind: TargetCard, ID: nearBear})
		_ = g.AttachForEffect(aura, TargetRef{Kind: TargetCard, ID: farBear})
		_ = g.AttachForEffect(curse, TargetRef{Kind: TargetPlayer, ID: far.ID})
		g.runStateChecksLocked()
	})
	got, ok := battlefieldCardByID(g, sword)
	if !ok || got.IsAttached() {
		t.Errorf("CR 801.9: the out-of-range Equipment is attached %v, on the battlefield %v; want unattached and staying", got.IsAttached(), ok)
	}
	if got, _ := battlefieldCardByID(g, nearSword); !got.IsAttachedTo(nearBear) {
		t.Error("the Equipment on a creature in range fell off")
	}
	for _, id := range []uuid.UUID{aura, curse} {
		if _, ok := battlefieldCardByID(g, id); ok || !graveyardHas(me, id) {
			t.Errorf("CR 801.8: Aura %v enchanting out of range is still on the battlefield", id)
		}
	}
	// A free-for-all table keeps the same attachments (no range).
	ffa := newFourPlayerActiveGame(t)
	b := pushAttachTestCard(ffa, ffa.Seats[2].ID, "Bear", "Creature — Bear")
	s := pushAttachTestCard(ffa, ffa.Seats[0].ID, "Sword", "Artifact — Equipment")
	ffa.WithWriteLock(func() {
		_ = ffa.AttachForEffect(s, TargetRef{Kind: TargetCard, ID: b})
		ffa.runStateChecksLocked()
	})
	if got, _ := battlefieldCardByID(ffa, s); !got.IsAttachedTo(b) {
		t.Error("a free-for-all table unattached an Equipment across the table")
	}
}

// CR 801.15 and 809.5c: "the game is a draw" is a draw for the effect's
// controller and every player in their range, who leave the game; the
// others play on. An emperor's draw is their team's. The general on seat
// 0 reaches their emperor (seat 1) and the opposing general on seat 5,
// so team 1 leaves with its emperor and seat 5 leaves too; seats 3 and 4
// are the last team standing and win.
func TestEmperorDrawIsForThePlayersInRange(t *testing.T) {
	g := newEmperorGame(t)
	var src uuid.UUID
	g.WithWriteLock(func() { src = pushReadyAttackerForTest(g, g.Seats[0].ID, "Divine Intervention", 0) })
	resolvingAs(g, g.Seats[0].ID, func() { g.DrawTheGameForEffect(src) })
	// The active emperor left mid-resolution, so the game-over check waits
	// for the next state-based pass (ADR 0057 Decision 3).
	g.WithWriteLock(func() { g.runStateChecksLocked() })
	for _, s := range []int{0, 1, 2, 5} {
		if p := g.Seats[s]; !p.Eliminated || p.LossCause != LeftInADraw {
			t.Errorf("seat %d: eliminated %v, cause %q, want a draw", s, p.Eliminated, p.LossCause)
		}
	}
	for _, s := range []int{3, 4} {
		if g.Seats[s].Eliminated {
			t.Errorf("seat %d, out of range, left the game", s)
		}
	}
	if g.State != StateEnded || g.Outcome == nil || g.Outcome.Kind != OutcomeWin {
		t.Fatalf("state %s, outcome %+v: the last team standing wins", g.State, g.Outcome)
	}
	if got := g.Outcome.WinnerSeatList(); !slices.Contains(got, 3) || !slices.Contains(got, 4) {
		t.Errorf("winners %v, want seats 3 and 4 among them", got)
	}

	// A draw that reaches everyone still in the game is the game's draw.
	g2 := newEmperorGame(t)
	g2.WithWriteLock(func() {
		src = pushReadyAttackerForTest(g2, g2.Seats[1].ID, "Divine Intervention", 0)
		g2.Seats[4].Eliminated = true
		g2.noteInfluenceSeatsLocked()
	})
	resolvingAs(g2, g2.Seats[1].ID, func() { g2.DrawTheGameForEffect(src) })
	if g2.State != StateEnded || g2.Outcome == nil || g2.Outcome.Kind != OutcomeDraw {
		t.Errorf("state %s, outcome %+v: a draw for everyone left ends the game in a draw", g2.State, g2.Outcome)
	}

	// A free-for-all table ends in a draw for everyone, as before.
	ffa := newFourPlayerActiveGame(t)
	ffa.WithWriteLock(func() { src = pushReadyAttackerForTest(ffa, ffa.Seats[0].ID, "Divine Intervention", 0) })
	resolvingAs(ffa, ffa.Seats[0].ID, func() { ffa.DrawTheGameForEffect(src) })
	if ffa.State != StateEnded || ffa.Outcome == nil || ffa.Outcome.Kind != OutcomeDraw {
		t.Errorf("a free-for-all draw: state %s, outcome %+v", ffa.State, ffa.Outcome)
	}
}

// CR 801.16: a mandatory loop is a draw for the player whose ability
// loops and everyone in their range; the others play on. The general on
// seat 3 reaches their emperor (seat 4) and the opposing general on seat
// 2, so team 2 leaves with its emperor and seat 2 leaves too; seats 0
// and 1 win.
func TestEmperorLoopDrawIsForThePlayersInRange(t *testing.T) {
	g := newEmperorGame(t)
	var src uuid.UUID
	g.WithWriteLock(func() {
		src = pushReadyAttackerForTest(g, g.Seats[3].ID, "Looping Engine", 0)
		g.LoopNotice = &LoopNotice{Source: src, Controller: g.Seats[3].ID, Mandatory: true}
		g.declareLoopDrawLocked(Event{Kind: EventResolve, Source: src})
	})
	for _, s := range []int{2, 3, 4, 5} {
		if p := g.Seats[s]; !p.Eliminated || p.LossCause != LeftInADraw {
			t.Errorf("seat %d: eliminated %v, cause %q, want a draw", s, p.Eliminated, p.LossCause)
		}
	}
	for _, s := range []int{0, 1} {
		if g.Seats[s].Eliminated {
			t.Errorf("seat %d, out of range, left the game", s)
		}
	}
	if g.State != StateEnded || g.Outcome == nil || g.Outcome.Kind != OutcomeWin {
		t.Errorf("state %s, outcome %+v: the last team standing wins", g.State, g.Outcome)
	}
	// The cause is a new value of an existing snapshot field, so a
	// restore reads it back (additive within the version, #522).
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.Restore()
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if got := r.Seats[3].LossCause; got != LeftInADraw {
		t.Errorf("restored cause %q, want %q", got, LeftInADraw)
	}
}

// CR 809.7: "Teammates can't manipulate each other's cards or
// permanents." A general can't tap their emperor's land for mana, cast a
// card from the emperor's hand, or block for the emperor (only the
// attacked player blocks, CR 802.4a), and the emperor can still do the
// first itself. Deploying a creature (CR 804.2) is the variant's one way
// to hand a permanent over, and it is the owner's own activation.
func TestEmperorTeammatesCantManipulateEachOthersCards(t *testing.T) {
	g := newEmperorGame(t)
	general, emperor := g.Seats[0], g.Seats[1]
	if !g.AreTeammates(general.ID, emperor.ID) || !g.IsEmperorLocked(emperor) {
		t.Fatal("seats 0 and 1 are not a general and their emperor")
	}
	var forest, spell uuid.UUID
	g.WithWriteLock(func() {
		forest = pushLandFor(g, emperor, "Forest", "Basic Land — Forest")
		c := NewCard("Grizzly Bears", emperor.ID)
		c.TypeLine = "Creature — Bear"
		c.ManaCost = "{1}{G}"
		emperor.Hand.PushTop(c)
		spell = c.InstanceID
	})
	if err := g.ActivateManaAbility(general.ID, forest, 0, ManaAbilityParams{}); err == nil {
		t.Error("the general tapped the emperor's land for mana")
	}
	if c, ok := battlefieldCardByID(g, forest); !ok || c.Tapped {
		t.Error("a refused activation tapped the emperor's land")
	}
	if general.ManaPool.Total() != 0 {
		t.Error("the general's pool holds the emperor's mana")
	}
	if err := g.CastSpell(general.ID, spell, CastSpellParams{}); err == nil {
		t.Error("the general cast a card from the emperor's hand")
	}
	if !slices.ContainsFunc(emperor.Hand.Cards, func(c Card) bool { return c.InstanceID == spell }) {
		t.Error("the emperor's card left their hand")
	}
	if g.DefendsWith(emperor.ID, general.ID) {
		t.Error("the general may block for the emperor")
	}
	if err := g.ActivateManaAbility(emperor.ID, forest, 0, ManaAbilityParams{}); err != nil {
		t.Errorf("the emperor can't tap their own land: %v", err)
	}
}

// CR 801.16 with a loop between two players' permanents: "the game is a
// draw for each player who controls an object that's involved in that
// loop, as well as for each player within the range of influence of any
// of those players". Seat 3's ability names the notice, and seat 5's
// is the loop's other half. Seat 3 reaches 2–4 and seat 5 reaches 4, 5
// and 0, so seat 0 draws too (it used to play on, read for seat 3 alone),
// and seat 4's draw takes its team (CR 809.5c). Seat 1, the other emperor,
// is out of both ranges and is left: its team wins.
func TestEmperorLoopDrawIsForEveryControllerInTheLoop(t *testing.T) {
	g := newEmperorGame(t)
	g.WithWriteLock(func() {
		a := pushReadyAttackerForTest(g, g.Seats[3].ID, "Looping Engine", 0)
		b := pushReadyAttackerForTest(g, g.Seats[5].ID, "Other Half", 0)
		at := g.loopThresholdLocked()
		g.TurnTally.LoopRun = map[string]int{
			TallyKey(a, "Looping Engine — loop"): at + 3,
			TallyKey(b, "Other Half — loop"):     at + 2,
		}
		g.LoopNotice = &LoopNotice{Source: a, Controller: g.Seats[3].ID, Mandatory: true}
		g.declareLoopDrawLocked(Event{Kind: EventResolve, Source: a})
	})
	for _, s := range []int{0, 2, 3, 4, 5} {
		if p := g.Seats[s]; !p.Eliminated || p.LossCause != LeftInADraw {
			t.Errorf("seat %d: eliminated %v, cause %q, want a draw", s, p.Eliminated, p.LossCause)
		}
	}
	if g.Seats[1].Eliminated {
		t.Error("seat 1, out of every involved player's range, left the game")
	}
	if g.State != StateEnded || g.Outcome == nil || g.Outcome.Kind != OutcomeWin {
		t.Errorf("state %s, outcome %+v: the last team standing wins", g.State, g.Outcome)
	}
}

// A run below the threshold is not part of the loop: an ability that
// resolved once on the way in doesn't make its controller involved.
func TestEmperorLoopDrawLeavesOutAnAbilityBelowTheThreshold(t *testing.T) {
	g := newEmperorGame(t)
	g.WithWriteLock(func() {
		a := pushReadyAttackerForTest(g, g.Seats[3].ID, "Looping Engine", 0)
		b := pushReadyAttackerForTest(g, g.Seats[5].ID, "Bystander", 0)
		g.TurnTally.LoopRun = map[string]int{
			TallyKey(a, "Looping Engine — loop"): g.loopThresholdLocked(),
			TallyKey(b, "Bystander — once"):      1,
		}
		g.LoopNotice = &LoopNotice{Source: a, Controller: g.Seats[3].ID, Mandatory: true}
		g.declareLoopDrawLocked(Event{Kind: EventResolve, Source: a})
	})
	if g.Seats[0].Eliminated {
		t.Error("seat 0 drew for an ability that resolved once")
	}
}

// CR 801.17: an effect that restarts the game (CR 727) is exempt from
// the limited range of influence, so every player in the game is in the
// new one. A general's Karn Liberated restarts all six seats, on the same
// teams, and the Emperor table carries over.
func TestEmperorRestartInvolvesEveryPlayer(t *testing.T) {
	g := newEmperorGame(t)
	teams := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		teams[p.ID] = p.Team
	}
	resolvingAs(g, g.Seats[0].ID, func() { g.RestartTheGameForEffect(g.Seats[0].ID, uuid.Nil, nil) })
	g.SettleResolution()
	if g.State != StateActive || !g.MulligansOpen {
		t.Fatalf("state %s, mulligans %v: want a new game in its mulligan window", g.State, g.MulligansOpen)
	}
	if !g.Settings.Emperor {
		t.Error("the new game is not an Emperor game")
	}
	if len(g.Seats) != EmperorSeats {
		t.Fatalf("%d seats in the new game, want %d", len(g.Seats), EmperorSeats)
	}
	for _, p := range g.Seats {
		if p.Eliminated || p.Hand.Size() != OpeningHandSize {
			t.Errorf("%s: eliminated %v, hand %d; every player is in the new game", p.Name, p.Eliminated, p.Hand.Size())
		}
		if p.Team != teams[p.ID] {
			t.Errorf("%s changed team: %d, was %d", p.Name, p.Team, teams[p.ID])
		}
	}
}
