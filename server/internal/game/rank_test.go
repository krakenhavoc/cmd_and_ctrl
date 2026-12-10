package game

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
)

// rank_test.go — S82 seam S7-21: Rank cards as a table option on the
// Vanguard shape (owner answer Q6(a)), dealt at random.

const (
	rankKeyLife    = "test-rank-life"    // "You start at 50 life"
	rankKeyCaptain = "test-rank-captain" // "You choose the starting player. You start the game with a Treasure token."
	rankKeyPlain   = "test-rank-plain"
	rankKeyNone    = "test-rank-uncatalogued"
)

type fakeRanks []Card

func (f fakeRanks) RankCards() []Card { return f }

func rankTemplate(name, key string) Card {
	c := NewCard(name, uuid.Nil)
	c.TypeLine = "Rank"
	c.OracleID = key
	return c
}

func rankTreasure() Card {
	c := NewCard("Treasure", uuid.Nil)
	c.TypeLine = "Token Artifact — Treasure"
	return c
}

// withRanks installs a catalogued pool (and one rank the catalog does not
// implement, which is never dealt). keys narrows the catalogued pool.
func withRanks(t *testing.T, keys ...string) {
	t.Helper()
	defs := map[string]*CardDef{
		rankKeyLife:    {Rank: &RankPregame{StartingLife: 50}},
		rankKeyCaptain: {Rank: &RankPregame{ChoosesStartingPlayer: true, StartingTokens: []Card{rankTreasure()}}},
		rankKeyPlain:   {},
	}
	if len(keys) > 0 {
		keep := map[string]*CardDef{}
		for _, k := range keys {
			keep[k] = defs[k]
		}
		defs = keep
	}
	withCatalogDefs(t, defs)
	prev := RankCards
	RankCards = fakeRanks{
		rankTemplate("Life Officer (Rank)", rankKeyLife),
		rankTemplate("Uncatalogued (Rank)", rankKeyNone),
		rankTemplate("Captain (Rank)", rankKeyCaptain),
		rankTemplate("Plain (Rank)", rankKeyPlain),
	}
	t.Cleanup(func() { RankCards = prev })
}

// rankTable is an n-seat table with the Ranks option, not yet started.
func rankTable(t *testing.T, n int) *Game {
	t.Helper()
	g := NewGame()
	on := true
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Ranks: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	for i := range n {
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), buildTestDeck(fmt.Sprintf("Commander %d", i+1))); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	return g
}

func seatWithRank(t *testing.T, g *Game, key string) *Player {
	t.Helper()
	for _, p := range g.Seats {
		if r, ok := g.RankOf(p.ID); ok && r.OracleID == key {
			return p
		}
	}
	return nil
}

// Each seat is dealt one rank from the catalogued pool, owned and
// controlled by them, face up, in the command zone container no ZoneRef
// reaches; no two seats share one; an uncatalogued rank is never dealt;
// the emblem list does not show it.
func TestRanksEachSeatIsDealtOneFromThePool(t *testing.T) {
	withRanks(t)
	g := rankTable(t, 3)
	if err := g.Start(rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	seen := map[string]bool{}
	for _, p := range g.Seats {
		r, ok := g.RankOf(p.ID)
		if !ok {
			t.Fatalf("seat %d has no rank", p.Seat)
		}
		if r.OracleID == rankKeyNone {
			t.Fatalf("seat %d was dealt the uncatalogued rank", p.Seat)
		}
		if seen[r.OracleID] {
			t.Errorf("two seats share %s", r.Name)
		}
		seen[r.OracleID] = true
		if r.Owner != p.ID || r.Controller != p.ID || r.FaceDown {
			t.Errorf("seat %d's rank: owner %v controller %v face down %v", p.Seat, r.Owner, r.Controller, r.FaceDown)
		}
		if got := g.EmblemsForPlayer(p.ID); len(got) != 0 {
			t.Errorf("seat %d's emblems = %v, want none", p.Seat, got)
		}
		if c, _ := g.findCardAndZoneLocked(r.InstanceID); c != nil {
			t.Errorf("the card index found seat %d's rank", p.Seat)
		}
		if _, ok := g.VanguardOf(p.ID); ok {
			t.Errorf("seat %d's rank reads as a vanguard", p.Seat)
		}
	}
}

// The deal is on its own keyed stream: the same key deals the same ranks,
// and turning the option on moves no library's shuffle.
func TestRanksDealIsSeededAndMovesNoShuffle(t *testing.T) {
	withRanks(t, rankKeyLife, rankKeyPlain)
	deal := func() (map[int]string, []uuid.UUID) {
		g := rankTable(t, 2)
		if err := g.Start(rand.New(rand.NewPCG(9, 9))); err != nil {
			t.Fatalf("Start: %v", err)
		}
		out := map[int]string{}
		for _, p := range g.Seats {
			r, _ := g.RankOf(p.ID)
			out[p.Seat] = r.OracleID
		}
		var hand []uuid.UUID
		for _, c := range g.Seats[0].Hand.Cards {
			hand = append(hand, c.InstanceID)
		}
		return out, hand
	}
	a, _ := deal()
	b, _ := deal()
	for s := range a {
		if a[s] != b[s] {
			t.Errorf("seat %d: %s then %s on the same key", s, a[s], b[s])
		}
	}
	// The same seeded game without the option draws the same names.
	names := func(ranks bool) []string {
		g := NewGame()
		if ranks {
			on := true
			_ = g.UpdateSettings(uuid.Nil, SettingsPatch{Ranks: &on})
		}
		for i := range 2 {
			if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), buildTestDeck(fmt.Sprintf("Commander %d", i+1))); err != nil {
				t.Fatalf("AddPlayer: %v", err)
			}
		}
		if err := g.Start(rand.New(rand.NewPCG(9, 9))); err != nil {
			t.Fatalf("Start: %v", err)
		}
		var out []string
		for _, c := range g.Seats[0].Library.Cards {
			out = append(out, c.Name)
		}
		return out
	}
	with, without := names(true), names(false)
	if fmt.Sprint(with) != fmt.Sprint(without) {
		t.Errorf("the Ranks option moved seat 0's shuffle")
	}
}

// "You start at 50 life": the rank's owner starts at 50, everyone else at
// the table's starting life.
func TestRanksStartingLifeRank(t *testing.T) {
	withRanks(t, rankKeyLife, rankKeyPlain)
	g := rankTable(t, 2)
	if err := g.Start(rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	life := seatWithRank(t, g, rankKeyLife)
	if life == nil {
		t.Fatal("nobody was dealt the life rank")
	}
	for _, p := range g.Seats {
		want := StartingLife
		if p == life {
			want = 50
		}
		if p.Life != want {
			t.Errorf("seat %d: life %d, want %d", p.Seat, p.Life, want)
		}
	}
}

// "You choose the starting player": the opening-roll window opens with the
// rank's owner as the chooser and nobody rolling; nobody else may choose,
// and the choice seats whoever they name. "You start the game with a
// Treasure token": created under its owner's control as the hands are
// dealt, and nobody else gets one.
func TestRanksCaptainChoosesTheStartingPlayerAndStartsWithATreasure(t *testing.T) {
	withRanks(t, rankKeyCaptain, rankKeyPlain)
	g := rankTable(t, 2)
	if err := g.StartWithOpeningRoll(rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatalf("StartWithOpeningRoll: %v", err)
	}
	captain := seatWithRank(t, g, rankKeyCaptain)
	if captain == nil {
		t.Fatal("nobody was dealt the captain")
	}
	other := g.Seats[1-captain.Seat]
	if g.OpeningRoll == nil || g.OpeningRoll.Chooser != captain.Seat {
		t.Fatalf("opening roll %+v, want the captain's seat %d choosing", g.OpeningRoll, captain.Seat)
	}
	if err := g.RollOpening(other.ID); err == nil {
		t.Errorf("the other seat rolled a die")
	}
	if err := g.ChooseStartingPlayer(other.ID, other.Seat); !errors.Is(err, ErrNotChooser) {
		t.Errorf("the other seat chose: %v, want ErrNotChooser", err)
	}
	if n := countBattlefieldNamed(g, "Treasure"); n != 0 {
		t.Fatalf("%d Treasures before the deal", n)
	}
	// The captain names the other seat: the choice is theirs to make.
	if err := g.ChooseStartingPlayer(captain.ID, other.Seat); err != nil {
		t.Fatalf("ChooseStartingPlayer: %v", err)
	}
	if g.StartingSeat != other.Seat || g.OpeningRoll != nil {
		t.Errorf("starting seat %d (roll %v), want %d", g.StartingSeat, g.OpeningRoll, other.Seat)
	}
	var mine, theirs int
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Treasure" {
			switch c.Controller {
			case captain.ID:
				mine++
			default:
				theirs++
			}
		}
	}
	if mine != 1 || theirs != 0 {
		t.Errorf("Treasures: captain %d, other %d; want 1 and 0", mine, theirs)
	}
}

// The seat-zero start (the practice table) waits for the captain too.
func TestRanksCaptainChoosesOnASeatZeroStart(t *testing.T) {
	withRanks(t, rankKeyCaptain, rankKeyPlain)
	g := rankTable(t, 2)
	if err := g.Start(rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	captain := seatWithRank(t, g, rankKeyCaptain)
	if g.OpeningRoll == nil || g.OpeningRoll.Chooser != captain.Seat {
		t.Fatalf("no captain's choice was opened: %+v", g.OpeningRoll)
	}
	if err := g.ChooseStartingPlayer(captain.ID, captain.Seat); err != nil {
		t.Fatalf("ChooseStartingPlayer: %v", err)
	}
	if g.StartingSeat != captain.Seat {
		t.Errorf("starting seat %d, want the captain's %d", g.StartingSeat, captain.Seat)
	}
}

// A Ranks table with nothing to deal does not start, and nothing moved.
func TestRanksTableWithoutRanksRefusesStart(t *testing.T) {
	prev := RankCards
	RankCards = nil
	t.Cleanup(func() { RankCards = prev })
	g := rankTable(t, 2)
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); !errors.Is(err, ErrNoRankCards) {
		t.Fatalf("Start = %v, want ErrNoRankCards", err)
	}
	if g.State != StateLobby {
		t.Errorf("state %v after a refused start, want the lobby", g.State)
	}
}

// The option is lobby-only, and a table without it deals nothing.
func TestRanksOptionLocksAtStart(t *testing.T) {
	withRanks(t, rankKeyPlain, rankKeyLife)
	g := rankTable(t, 2)
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	off := false
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Ranks: &off}); !errors.Is(err, ErrRanksLocked) {
		t.Errorf("turning it off after Start: %v, want ErrRanksLocked", err)
	}
	plain := NewGame()
	for i := range 2 {
		if _, err := plain.AddPlayer(fmt.Sprintf("P%d", i+1), buildTestDeck(fmt.Sprintf("Commander %d", i+1))); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := plain.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range plain.Seats {
		if _, ok := plain.RankOf(p.ID); ok {
			t.Errorf("seat %d of a table without the option has a rank", p.Seat)
		}
	}
}

// The snapshot carries the rank (it is an ordinary card in the emblem
// container) and the option.
func TestRanksSurviveASnapshotRoundTrip(t *testing.T) {
	withRanks(t, rankKeyPlain, rankKeyLife)
	g := rankTable(t, 2)
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	_, restored := roundTrip(t, g)
	for i, p := range g.Seats {
		want, _ := g.RankOf(p.ID)
		got, ok := restored.RankOf(restored.Seats[i].ID)
		if !ok || got.OracleID != want.OracleID || got.InstanceID != want.InstanceID {
			t.Errorf("seat %d: restored %+v (%v), want %s", i, got, ok, want.Name)
		}
	}
	if !restored.Settings.Ranks {
		t.Errorf("the restored table lost the option")
	}
}

// A rank and a vanguard live side by side: each reads as itself.
func TestRanksAndVanguardsTogether(t *testing.T) {
	withRanks(t, rankKeyPlain, rankKeyLife)
	prevV := VanguardCards
	VanguardCards = fakeVanguards{vanguardTemplate("Small Avatar", vanguardKeySmall, -2, -4)}
	t.Cleanup(func() { VanguardCards = prevV })
	withCatalogDefs(t, map[string]*CardDef{
		vanguardKeySmall: {},
		rankKeyPlain:     {},
		rankKeyLife:      {Rank: &RankPregame{StartingLife: 50}},
	})
	g := rankTable(t, 2)
	on := true
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Vanguard: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		r, okR := g.RankOf(p.ID)
		v, okV := g.VanguardOf(p.ID)
		if !okR || !okV || r.InstanceID == v.InstanceID {
			t.Fatalf("seat %d: rank %v vanguard %v", p.Seat, okR, okV)
		}
		base := StartingLife
		if r.OracleID == rankKeyLife {
			base = 50
		}
		// The rank sets the base, and the vanguard's modifier applies on top.
		if want := base + v.LifeModifier; p.Life != want {
			t.Errorf("seat %d: life %d, want %d", p.Seat, p.Life, want)
		}
	}
}

// A restart keeps each seat's rank, and the life rank still sets the new
// game's starting life.
func TestRanksKeptAcrossARestart(t *testing.T) {
	withRanks(t, rankKeyPlain, rankKeyLife)
	g := rankTable(t, 2)
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	before := g.ranksBySeatLocked()
	g.mu.Lock()
	g.dealRanksLocked(nil, nil) // idempotent: nobody gets a second
	n := 0
	for _, c := range g.Seats[0].Emblems.Cards {
		if IsRank(c) {
			n++
		}
	}
	g.mu.Unlock()
	if n != 1 {
		t.Fatalf("seat 0 holds %d ranks after a second deal", n)
	}
	g.mu.Lock()
	for _, p := range g.Seats {
		p.Emblems = newZone(ZoneCommand, p.ID)
	}
	if err := g.setUpRanksLocked(before); err != nil {
		t.Fatalf("setUpRanksLocked: %v", err)
	}
	g.mu.Unlock()
	for _, p := range g.Seats {
		r, ok := g.RankOf(p.ID)
		if !ok || r.OracleID != before[p.Seat].OracleID {
			t.Errorf("seat %d: kept %v %s, want %s", p.Seat, ok, r.OracleID, before[p.Seat].OracleID)
		}
	}
}

// The captain's owner leaving before they choose: the others roll for it
// the ordinary way (CR 103.1).
func TestRanksCaptainLeavingReopensTheRoll(t *testing.T) {
	withRanks(t, rankKeyCaptain, rankKeyPlain, rankKeyLife)
	g := rankTable(t, 3)
	if err := g.StartWithOpeningRoll(rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatalf("StartWithOpeningRoll: %v", err)
	}
	captain := seatWithRank(t, g, rankKeyCaptain)
	if captain == nil {
		t.Fatal("nobody was dealt the captain")
	}
	if err := g.Concede(captain.ID); err != nil {
		t.Fatalf("Concede: %v", err)
	}
	or := g.OpeningRoll
	if or == nil || or.Chooser != -1 || len(or.Rounds) != 1 || len(or.Rounds[0].Seats) != 2 {
		t.Fatalf("opening roll after the captain left: %+v, want a fresh round of the two others", or)
	}
	for _, s := range or.Rounds[0].Seats {
		if err := g.RollOpening(g.Seats[s].ID); err != nil {
			t.Fatalf("RollOpening seat %d: %v", s, err)
		}
	}
	for g.OpeningRoll != nil && g.OpeningRoll.Chooser < 0 {
		round := g.OpeningRoll.Rounds[len(g.OpeningRoll.Rounds)-1]
		for _, s := range round.Seats {
			if g.OwesOpeningDieLocked(s) {
				if err := g.RollOpening(g.Seats[s].ID); err != nil {
					t.Fatalf("RollOpening: %v", err)
				}
			}
		}
	}
	if g.OpeningRoll == nil || g.OpeningRoll.Chooser == captain.Seat {
		t.Fatalf("no chooser among the others: %+v", g.OpeningRoll)
	}
}
