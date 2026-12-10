package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// cast_fixed_targets_test.go — S10-16: a permission that fixes the cast's
// targets fills an empty announcement, refuses any other, and narrows the
// target walk only for a cast of the card it names.

func TestFixedCastTargetsFillAnEmptyAnnouncementAndRefuseOthers(t *testing.T) {
	g := NewGame()
	pinned, other := uuid.New(), uuid.New()
	grant := &CastPermission{FixedTargets: []uuid.UUID{pinned}}
	got, err := g.applyFixedCastTargetsLocked(grant, CastSpellParams{})
	if err != nil || len(got.Targets) != 1 || got.Targets[0].ID != pinned || got.Targets[0].Kind != TargetCard {
		t.Fatalf("empty announcement: %+v, %v; want the pinned card", got.Targets, err)
	}
	if _, err := g.applyFixedCastTargetsLocked(grant, CastSpellParams{Targets: []TargetRef{{Kind: TargetCard, ID: other}}}); !errors.Is(err, ErrIllegalTarget) {
		t.Fatalf("another target: %v, want an illegal target", err)
	}
	if _, err := g.applyFixedCastTargetsLocked(grant, CastSpellParams{Targets: []TargetRef{{Kind: TargetCard, ID: pinned}}}); err != nil {
		t.Fatalf("the pinned target: %v", err)
	}
	if got, err := g.applyFixedCastTargetsLocked(&CastPermission{}, CastSpellParams{Targets: []TargetRef{{Kind: TargetCard, ID: other}}}); err != nil || got.Targets[0].ID != other {
		t.Fatalf("a permission that pins nothing changed the cast: %+v, %v", got.Targets, err)
	}
}

func TestPinnedCastTargetsNarrowOnlyTheNamedCardsCast(t *testing.T) {
	g := NewGame()
	p := &Player{ID: uuid.New()}
	g.Seats = []*Player{p}
	card := Card{InstanceID: uuid.New(), ObjectEpoch: 2}
	pinned := uuid.New()
	p.CastPermissions = []CastPermission{{
		Player: p.ID, Zone: ZoneLibrary, Scope: ScopeCards,
		Cards:        []PermissionCardRef{{ID: card.InstanceID, Epoch: card.ObjectEpoch}},
		FixedTargets: []uuid.UUID{pinned},
	}}
	lt := LegalTargets{Players: []uuid.UUID{p.ID}, Cards: []uuid.UUID{uuid.New(), pinned}}
	got, ok := g.pinnedCastTargetsLocked(SourceCast(p.ID, &card))
	if !ok {
		t.Fatal("the cast of the named card is not pinned")
	}
	if n := keepPinnedTargets(lt, got); len(n.Players) != 0 || len(n.Cards) != 1 || n.Cards[0] != pinned {
		t.Errorf("narrowed to %+v, want the pinned card alone", n)
	}
	if _, ok := g.pinnedCastTargetsLocked(SourceActivating(p.ID, &card)); ok {
		t.Error("an activation is pinned")
	}
	moved := card
	moved.ObjectEpoch++
	if _, ok := g.pinnedCastTargetsLocked(SourceCast(p.ID, &moved)); ok {
		t.Error("the card as a new object (CR 400.7) is still pinned")
	}
}
