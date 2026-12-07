package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// vanguard_pregame_test.go — a vanguard's "at the beginning of the game, choose a
// creature type" (S82 GAP7 f231, ADR 0232, #6479).

const vanguardKeyChoosesType = "test-vanguard-chooses-type"

func withTypeChoosingVanguard(t *testing.T) {
	t.Helper()
	withCatalogDefs(t, map[string]*CardDef{
		vanguardKeyChoosesType: {Pregame: &ConspiracyPregame{ChooseCreatureType: true}},
	})
	prev := VanguardCards
	VanguardCards = fakeVanguards{vanguardTemplate("Chooser Avatar", vanguardKeyChoosesType, 0, 0)}
	t.Cleanup(func() { VanguardCards = prev })
}

func openTypePrompt(g *Game, chooser uuid.UUID) *PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceCreatureType && c.Chooser == chooser {
			return c
		}
	}
	return nil
}

// The deal waits for every seat's answer; the answer is the vanguard's own
// type; the hands are dealt once the last seat has answered.
func TestAVanguardsStartOfGameTypeChoiceHoldsTheDealAndIsStored(t *testing.T) {
	withTypeChoosingVanguard(t)
	g := vanguardGameOf(t, 2)
	a, b := g.Seats[0], g.Seats[1]
	pa, pb := openTypePrompt(g, a.ID), openTypePrompt(g, b.ID)
	if pa == nil || pb == nil {
		t.Fatalf("prompts before the deal: seat 0 %v, seat 1 %v", pa != nil, pb != nil)
	}
	if a.Hand.Size() != 0 || g.PendingDealSeat == nil {
		t.Fatalf("a hand was dealt (%d cards) before the types were chosen", a.Hand.Size())
	}
	if err := g.KeepHand(a.ID); !errors.Is(err, ErrDealPending) {
		t.Errorf("KeepHand while the deal waits: %v, want ErrDealPending", err)
	}
	if err := g.ResolveCreatureTypeChoice(pa.ID, a.ID, "elf"); err != nil {
		t.Fatalf("ResolveCreatureTypeChoice: %v", err)
	}
	if a.Hand.Size() != 0 {
		t.Fatalf("the deal went on with seat 1's type unchosen (hand %d)", a.Hand.Size())
	}
	if err := g.ResolveCreatureTypeChoice(pb.ID, b.ID, "Goblin"); err != nil {
		t.Fatalf("ResolveCreatureTypeChoice: %v", err)
	}
	if a.Hand.Size() != OpeningHandSize || b.Hand.Size() != OpeningHandSize {
		t.Errorf("hands %d and %d after the answers, want %d", a.Hand.Size(), b.Hand.Size(), OpeningHandSize)
	}
	va, _ := g.VanguardOf(a.ID)
	vb, _ := g.VanguardOf(b.ID)
	if va.NamedTribe != "Elf" || vb.NamedTribe != "Goblin" {
		t.Errorf("chosen types %q and %q, want Elf and Goblin (canonical spelling)", va.NamedTribe, vb.NamedTribe)
	}
	if openTypePrompt(g, a.ID) != nil || openTypePrompt(g, b.ID) != nil {
		t.Error("a prompt is still open after both answers")
	}
}

// The open prompt is a restore point: it is keyed, and the deal goes on from the
// restored table.
func TestAVanguardsStartOfGameTypeChoiceSurvivesARestore(t *testing.T) {
	withTypeChoosingVanguard(t)
	g := vanguardGameOf(t, 2)
	restored := strictRestoreMidPrompt(t, g)
	for _, p := range restored.Seats {
		pick := openTypePrompt(restored, p.ID)
		if pick == nil {
			t.Fatalf("the restored table lost seat %d's prompt", p.Seat)
		}
		if err := restored.ResolveCreatureTypeChoice(pick.ID, p.ID, "Wizard"); err != nil {
			t.Fatalf("ResolveCreatureTypeChoice: %v", err)
		}
	}
	for _, p := range restored.Seats {
		v, _ := restored.VanguardOf(p.ID)
		if p.Hand.Size() != OpeningHandSize || v.NamedTribe != "Wizard" {
			t.Errorf("seat %d: hand %d, type %q after the restored deal", p.Seat, p.Hand.Size(), v.NamedTribe)
		}
	}
}

// A vanguard whose entry declares no such choice asks nothing.
func TestAVanguardWithoutAStartOfGameChoiceAsksNothing(t *testing.T) {
	withVanguards(t)
	g := vanguardGame(t)
	for _, p := range g.Seats {
		if openTypePrompt(g, p.ID) != nil {
			t.Errorf("seat %d was asked for a creature type", p.Seat)
		}
	}
}
