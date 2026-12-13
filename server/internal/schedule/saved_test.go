package schedule

// Tests for seats saved for friends (ADR 0215 slice 9): a saved seat
// counts as taken ahead of the list, Reserve takes it at the time it was
// saved, Leave declines it, the host can take it back, and the doors
// opening returns every unanswered one to the list.

import (
	"errors"
	"testing"
	"time"
)

func TestSavedSeatsAtSchedulingAreTakenAheadOfTheList(t *testing.T) {
	f := newFixture(t, "ann", "bob", "cat", "dan", "eve")
	d := draft(f.now.Add(24*time.Hour), 3)
	d.Friends = []string{"bob", "bob", " "}
	p, err := f.s.Create(ctx, f.now, "ann", d, nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if p.Saved != 1 {
		t.Fatalf("Saved = %d, want 1 (repeats and blanks dropped)", p.Saved)
	}
	f.reserve(t, p.ID, "cat")
	f.reserve(t, p.ID, "dan")
	if got := f.states(t, p.ID); got != "ann:seat cat:seat dan:waiting" {
		t.Fatalf("with bob's seat saved: %s", got)
	}
	// Bob takes the seat saved for him, ahead of Cat and Dan.
	f.reserve(t, p.ID, "bob")
	if got := f.states(t, p.ID); got != "ann:seat bob:seat cat:seat dan:waiting" {
		t.Fatalf("after bob confirmed: %s", got)
	}
	got, _, _ := f.s.Get(ctx, p.ID)
	if got.Saved != 0 {
		t.Errorf("Saved after confirming = %d", got.Saved)
	}

	// Too many friends, and the host as a friend.
	d.Friends = []string{"bob", "cat", "dan"}
	if _, err := f.s.Create(ctx, f.now, "ann", d, nil); !errors.Is(err, ErrTooManyFriends) {
		t.Errorf("three friends at a three-player table: %v", err)
	}
	d.Friends = []string{"ann"}
	if _, err := f.s.Create(ctx, f.now, "ann", d, nil); !errors.Is(err, ErrIsHost) {
		t.Errorf("the host as a friend: %v", err)
	}
}

func TestDecliningAndTakingBackPassTheSeatDownTheList(t *testing.T) {
	f := newFixture(t, "ann", "bob", "cat", "dan", "eve")
	p := f.plan(t, "ann", 3)
	if _, _, err := f.s.Save(ctx, f.now, p.ID, "ann", "bob"); err != nil {
		t.Fatalf("Save bob: %v", err)
	}
	if _, _, err := f.s.Save(ctx, f.now, p.ID, "ann", "cat"); err != nil {
		t.Fatalf("Save cat: %v", err)
	}
	if _, _, err := f.s.Save(ctx, f.now, p.ID, "ann", "dan"); !errors.Is(err, ErrNoSeatToSave) {
		t.Fatalf("a third saved seat at three players: %v", err)
	}
	// Saving again is no change.
	if p2, _, err := f.s.Save(ctx, f.now, p.ID, "ann", "bob"); err != nil || p2.Saved != 2 {
		t.Fatalf("saving bob again: %d %v", p2.Saved, err)
	}
	if _, _, err := f.s.Save(ctx, f.now, p.ID, "bob", "dan"); !errors.Is(err, ErrNotHost) {
		t.Errorf("a guest saving a seat: %v", err)
	}
	f.reserve(t, p.ID, "dan")
	f.reserve(t, p.ID, "eve")
	if got := f.states(t, p.ID); got != "ann:seat dan:waiting eve:waiting" {
		t.Fatalf("with two seats saved: %s", got)
	}
	if _, _, err := f.s.Save(ctx, f.now, p.ID, "ann", "dan"); !errors.Is(err, ErrOnList) {
		t.Errorf("saving a seat for someone on the list: %v", err)
	}
	// Bob declines: Dan moves up.
	if _, _, gone, err := f.s.Leave(ctx, f.now, p.ID, "bob"); err != nil || gone.UserID != "bob" {
		t.Fatalf("bob declines: %+v %v", gone, err)
	}
	if got := f.states(t, p.ID); got != "ann:seat dan:seat eve:waiting" {
		t.Fatalf("after bob declined: %s", got)
	}
	// Ann takes Cat's back: Eve moves up.
	if _, _, err := f.s.Unsave(ctx, f.now, p.ID, "ann", "cat"); err != nil {
		t.Fatalf("Unsave: %v", err)
	}
	if got := f.states(t, p.ID); got != "ann:seat dan:seat eve:seat" {
		t.Fatalf("after taking cat's back: %s", got)
	}
	if _, _, err := f.s.Unsave(ctx, f.now, p.ID, "ann", "cat"); !errors.Is(err, ErrNotSaved) {
		t.Errorf("taking back a seat twice: %v", err)
	}
}

func TestResizingKeepsRoomForTheSavedSeats(t *testing.T) {
	f := newFixture(t, "ann", "bob", "cat")
	d := draft(f.now.Add(24*time.Hour), 3)
	d.Friends = []string{"bob", "cat"}
	p, err := f.s.Create(ctx, f.now, "ann", d, nil)
	if err != nil {
		t.Fatal(err)
	}
	two := 2
	if _, _, _, err := f.s.Update(ctx, f.now, p.ID, "ann", Patch{Players: &two}, nil); !errors.Is(err, ErrSavedSeats) {
		t.Errorf("two players with two seats saved: %v", err)
	}
}

func TestTheDoorsOpeningReturnUnansweredSavedSeats(t *testing.T) {
	f := newFixture(t, "ann", "bob", "cat")
	d := draft(f.now.Add(24*time.Hour), 2)
	d.Friends = []string{"bob"}
	p, err := f.s.Create(ctx, f.now, "ann", d, nil)
	if err != nil {
		t.Fatal(err)
	}
	f.reserve(t, p.ID, "cat")
	f.now = p.DoorsOpenAt()
	if _, _, err := f.s.Open(ctx, f.now, p.ID, f.game(t)); err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got := f.states(t, p.ID); got != "ann:held cat:held" {
		t.Fatalf("after doors-open: %s", got)
	}
	if mine, err := f.s.SavedFor(ctx, "bob"); err != nil || len(mine) != 0 {
		t.Errorf("SavedFor bob after the doors opened: %d %v", len(mine), err)
	}
}

func TestDropSavedBetweenAndSavedFor(t *testing.T) {
	f := newFixture(t, "ann", "bob", "cat")
	d := draft(f.now.Add(24*time.Hour), 4)
	d.Friends = []string{"bob", "cat"}
	p, err := f.s.Create(ctx, f.now, "ann", d, nil)
	if err != nil {
		t.Fatal(err)
	}
	if mine, err := f.s.SavedFor(ctx, "bob"); err != nil || len(mine) != 1 || mine[0].Plan.ID != p.ID {
		t.Fatalf("SavedFor bob: %+v %v", mine, err)
	}
	saved, err := f.s.SavedOn(ctx, p.ID)
	if err != nil || len(saved) != 2 || saved[0].Name == "" {
		t.Fatalf("SavedOn: %+v %v", saved, err)
	}
	changed, err := f.s.DropSavedBetween(ctx, f.now, "bob", "ann")
	if err != nil || len(changed) != 1 {
		t.Fatalf("DropSavedBetween: %v %v", changed, err)
	}
	got, _, _ := f.s.Get(ctx, p.ID)
	if got.Saved != 1 {
		t.Errorf("Saved after the block = %d, want cat's only", got.Saved)
	}
}

func TestForgetAccountDropsTheSeatsSavedForThePerson(t *testing.T) {
	f := newFixture(t, "ann", "bob", "cat")
	d := draft(f.now.Add(24*time.Hour), 2)
	d.Friends = []string{"bob"}
	p, err := f.s.Create(ctx, f.now, "ann", d, nil)
	if err != nil {
		t.Fatal(err)
	}
	f.reserve(t, p.ID, "cat")
	tx, err := f.d.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	c, err := ForgetAccount(ctx, tx, "bob", "d-bob", f.now)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if c.Saved != 1 {
		t.Errorf("Saved = %d, want 1", c.Saved)
	}
	if got := f.states(t, p.ID); got != "ann:seat cat:seat" {
		t.Errorf("after bob's account went: %s", got)
	}
}
