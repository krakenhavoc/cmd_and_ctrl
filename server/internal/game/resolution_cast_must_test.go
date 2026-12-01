package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// resolution_cast_must_test.go — S82 #5458: "the player casts it without
// paying its mana cost if able" (Omen Machine, Wild Evocation). CR 608.2g: "If
// an effect specifically instructs … a player to cast a spell during
// resolution, they do so". The decline of a MustCast resolution_cast prompt is
// refused while a candidate can be cast, and accepted when none can.

func withResolutionCastProbe(t *testing.T, able bool) {
	t.Helper()
	prev := resolutionCastProbe
	SetResolutionCastProbe(func(*Game, uuid.UUID, uuid.UUID) bool { return able })
	t.Cleanup(func() { resolutionCastProbe = prev })
}

func queueMustCast(t *testing.T, g *Game, must bool) (uuid.UUID, uuid.UUID) {
	t.Helper()
	me := g.Seats[0]
	card := seedLibraryTop(me, "Bear", "Creature — Bear")
	var id uuid.UUID
	g.WithWriteLock(func() {
		id = g.QueueChoiceForEffect(PendingChoice{
			Kind: PendingChoiceResolutionCast, Chooser: me.ID, Count: 1, Reason: "Omen Machine",
			DiscardOptions: []uuid.UUID{card}, MustCast: must,
		})
	})
	if id == uuid.Nil {
		t.Fatal("the prompt was not queued")
	}
	return id, me.ID
}

func TestMustCastRefusesTheDeclineWhileACastExists(t *testing.T) {
	withResolutionCastProbe(t, true)
	g := newActiveGame(t)
	id, me := queueMustCast(t, g, true)
	if err := g.ResolvePendingChoice(id, me, nil); !errors.Is(err, ErrResolutionCastRequired) {
		t.Fatalf("decline with a legal cast: %v, want ErrResolutionCastRequired", err)
	}
	if g.choiceIndexLocked(id) < 0 {
		t.Error("the refused decline took the prompt off the queue")
	}
}

func TestMustCastAcceptsTheDeclineWhenNoCastExists(t *testing.T) {
	withResolutionCastProbe(t, false)
	g := newActiveGame(t)
	id, me := queueMustCast(t, g, true)
	if err := g.ResolvePendingChoice(id, me, nil); err != nil {
		t.Fatalf("decline with no legal cast (\"if able\"): %v", err)
	}
}

// A "may" prompt is untouched: its decline is always legal.
func TestMayCastDeclineIsAlwaysLegal(t *testing.T) {
	withResolutionCastProbe(t, true)
	g := newActiveGame(t)
	id, me := queueMustCast(t, g, false)
	if err := g.ResolvePendingChoice(id, me, nil); err != nil {
		t.Fatalf("decline of a may-cast prompt: %v", err)
	}
}

func TestMustCastSurvivesARoundTrip(t *testing.T) {
	g := newActiveGame(t)
	id, _ := queueMustCast(t, g, true)
	_, restored := roundTrip(t, g)
	i := restored.choiceIndexLocked(id)
	if i < 0 || !restored.PendingChoices[i].MustCast {
		t.Error("the restored prompt forgot that its cast is required")
	}
}
