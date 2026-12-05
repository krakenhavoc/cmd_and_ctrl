package game

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
)

// vanguard_test.go — S82 seam S7-20, ADR 0232: Vanguard as a table
// option (CR 313, CR 902).

const (
	vanguardKeyBig   = "test-vanguard-big"   // hand +2, life +5
	vanguardKeySmall = "test-vanguard-small" // hand -2, life -4
	vanguardKeyNone  = "test-vanguard-uncatalogued"
)

type fakeVanguards []Card

func (f fakeVanguards) VanguardCards() []Card { return f }

func vanguardTemplate(name, key string, hand, life int) Card {
	c := NewCard(name, uuid.Nil)
	c.TypeLine = "Vanguard"
	c.OracleID = key
	c.HandModifier, c.LifeModifier = hand, life
	return c
}

// withVanguards installs a two-card catalogued pool (and one vanguard
// the catalog does not implement, which is never dealt).
func withVanguards(t *testing.T) {
	t.Helper()
	withCatalogDefs(t, map[string]*CardDef{
		vanguardKeyBig:   {},
		vanguardKeySmall: {},
	})
	prev := VanguardCards
	VanguardCards = fakeVanguards{
		vanguardTemplate("Big Avatar", vanguardKeyBig, 2, 5),
		vanguardTemplate("Uncatalogued Avatar", vanguardKeyNone, 9, 9),
		vanguardTemplate("Small Avatar", vanguardKeySmall, -2, -4),
	}
	t.Cleanup(func() { VanguardCards = prev })
}

// vanguardGame starts a two-seat Vanguard game. No hand is kept.
func vanguardGame(t *testing.T) *Game { return vanguardGameOf(t, 2) }

// vanguardGameOf starts an n-seat Vanguard game. No hand is kept.
func vanguardGameOf(t *testing.T, n int) *Game {
	t.Helper()
	g := NewGame()
	on := true
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Vanguard: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	for i := range n {
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), buildTestDeck(fmt.Sprintf("Commander %d", i+1))); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g
}

// CR 902.3, 313.5: each player has one vanguard face up in the command
// zone from the start, owned and controlled by them; no two seats share
// one while the pool lasts; an uncatalogued vanguard is never dealt.
func TestVanguardEachSeatIsDealtOneFromThePool(t *testing.T) {
	withVanguards(t)
	g := vanguardGame(t)
	seen := map[string]bool{}
	for _, p := range g.Seats {
		v, ok := g.VanguardOf(p.ID)
		if !ok {
			t.Fatalf("seat %d has no vanguard", p.Seat)
		}
		if v.OracleID == vanguardKeyNone {
			t.Fatalf("seat %d was dealt the uncatalogued vanguard", p.Seat)
		}
		if seen[v.OracleID] {
			t.Errorf("two seats share %s", v.Name)
		}
		seen[v.OracleID] = true
		if v.Owner != p.ID || v.Controller != p.ID {
			t.Errorf("seat %d's vanguard owner/controller = %v/%v, want the seat", p.Seat, v.Owner, v.Controller)
		}
		if v.FaceDown {
			t.Errorf("seat %d's vanguard is face down", p.Seat)
		}
		// It is not an emblem, and the emblem list does not show it.
		if got := g.EmblemsForPlayer(p.ID); len(got) != 0 {
			t.Errorf("seat %d's emblems = %v, want none", p.Seat, got)
		}
		// CR 313.2: no ZoneRef reaches it.
		if c, _ := g.findCardAndZoneLocked(v.InstanceID); c != nil {
			t.Errorf("the card index found seat %d's vanguard", p.Seat)
		}
	}
}

// CR 902.4 (owner answer Q5(b): on top of Commander's 40), CR 902.5 and
// CR 902.5b: starting life, the opening hand and the maximum hand size
// are modified by the vanguard's printed modifiers.
func TestVanguardModifiersSetLifeHandAndMaximumHandSize(t *testing.T) {
	withVanguards(t)
	g := vanguardGame(t)
	for _, p := range g.Seats {
		v, _ := g.VanguardOf(p.ID)
		if want := StartingLife + v.LifeModifier; p.Life != want {
			t.Errorf("%s: life %d, want %d", v.Name, p.Life, want)
		}
		if want := OpeningHandSize + v.HandModifier; p.Hand.Size() != want {
			t.Errorf("%s: opening hand %d, want %d", v.Name, p.Hand.Size(), want)
		}
		if want := DefaultMaxHandSize + v.HandModifier; g.EffectiveMaxHandSizeLocked(p) != want {
			t.Errorf("%s: maximum hand size %d, want %d", v.Name, g.EffectiveMaxHandSizeLocked(p), want)
		}
	}
}

// CR 902.5a: a mulligan draws a new hand of the starting hand size.
func TestVanguardMulliganDrawsTheModifiedHandSize(t *testing.T) {
	withVanguards(t)
	g := vanguardGame(t)
	for g.MulligansOpen {
		d := g.Seats[g.MulliganDeciderLocked()]
		v, _ := g.VanguardOf(d.ID)
		if d.MulligansTaken == 0 {
			if err := g.Mulligan(d.ID, 0); err != nil {
				t.Fatalf("Mulligan: %v", err)
			}
			if want := OpeningHandSize + v.HandModifier; d.Hand.Size() != want {
				t.Errorf("%s: mulligan hand %d, want %d", v.Name, d.Hand.Size(), want)
			}
			continue
		}
		break
	}
}

// ADR 0232 §2: a Vanguard table with nothing to deal does not start, and
// nothing moved.
func TestVanguardTableWithoutVanguardsRefusesStart(t *testing.T) {
	prev := VanguardCards
	VanguardCards = nil
	t.Cleanup(func() { VanguardCards = prev })
	g := NewGame()
	on := true
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Vanguard: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	for i := range 2 {
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), buildTestDeck(fmt.Sprintf("Commander %d", i+1))); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); !errors.Is(err, ErrNoVanguardCards) {
		t.Fatalf("Start = %v, want ErrNoVanguardCards", err)
	}
	if g.State != StateLobby {
		t.Errorf("state %v after a refused start, want the lobby", g.State)
	}
}

// ADR 0232 §1: the option is lobby-only, and a table without it deals
// nothing.
func TestVanguardOptionLocksAtStart(t *testing.T) {
	withVanguards(t)
	g := vanguardGame(t)
	off := false
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Vanguard: &off}); !errors.Is(err, ErrVanguardLocked) {
		t.Errorf("turning it off after Start: %v, want ErrVanguardLocked", err)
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
		if _, ok := plain.VanguardOf(p.ID); ok {
			t.Errorf("seat %d of a table without the option has a vanguard", p.Seat)
		}
		if p.Life != StartingLife || p.Hand.Size() != OpeningHandSize {
			t.Errorf("seat %d: life %d hand %d, want %d and %d", p.Seat, p.Life, p.Hand.Size(), StartingLife, OpeningHandSize)
		}
	}
	on := true
	if err := plain.UpdateSettings(uuid.Nil, SettingsPatch{Vanguard: &on}); !errors.Is(err, ErrVanguardLocked) {
		t.Errorf("turning it on mid-game: %v, want ErrVanguardLocked", err)
	}
}

// The snapshot carries the vanguard and its modifiers (additive within
// v9), so a restored game still has the maximum hand size it had.
func TestVanguardSurvivesASnapshotRoundTrip(t *testing.T) {
	withVanguards(t)
	g := vanguardGame(t)
	_, restored := roundTrip(t, g)
	for i, p := range g.Seats {
		want, _ := g.VanguardOf(p.ID)
		rp := restored.Seats[i]
		got, ok := restored.VanguardOf(rp.ID)
		if !ok {
			t.Fatalf("seat %d lost its vanguard", i)
		}
		if got.OracleID != want.OracleID || got.HandModifier != want.HandModifier || got.LifeModifier != want.LifeModifier {
			t.Errorf("seat %d: restored %+v, want %+v", i, got, want)
		}
		if restored.EffectiveMaxHandSizeLocked(rp) != g.EffectiveMaxHandSizeLocked(p) {
			t.Errorf("seat %d: restored maximum hand size %d, want %d", i, restored.EffectiveMaxHandSizeLocked(rp), g.EffectiveMaxHandSizeLocked(p))
		}
		if !restored.Settings.Vanguard {
			t.Errorf("the restored table lost the option")
		}
	}
}

// CR 800.4a: a player who leaves the game takes their vanguard with
// them, as they take their emblems. A third seat shares a vanguard once
// the two-card pool runs out.
func TestVanguardLeavesWithItsOwner(t *testing.T) {
	withVanguards(t)
	g := vanguardGameOf(t, 3)
	if _, ok := g.VanguardOf(g.Seats[2].ID); !ok {
		t.Fatalf("the third seat was dealt no vanguard from a two-card pool")
	}
	for g.MulligansOpen {
		if err := g.KeepHand(g.Seats[g.MulliganDeciderLocked()].ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	leaver := g.Seats[1]
	if err := g.Concede(leaver.ID); err != nil {
		t.Fatalf("Concede: %v", err)
	}
	if _, ok := g.VanguardOf(leaver.ID); ok {
		t.Errorf("the vanguard stayed after its owner left")
	}
}
