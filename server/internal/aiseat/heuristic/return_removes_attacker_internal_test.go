package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// return_removes_attacker_internal_test.go pins #10429 on look52's
// window: seed 520004104 (game 5 of `--games 8 --seed 520004100` on
// esper-control, jund-landfall, mono-red-aggro, atraxa-superfriends),
// round 11, jund-landfall's declare attackers step, seq 2292.
// atraxa-superfriends is on 12 life with one untapped 2/2 Spirit and
// Swords to Plowshares; Omnath, Locus of Rage and three 5/5 Elementals
// attack it for 20. Develop held Swords and died after the chump.

const swordsAtOmnath = "Cast Swords to Plowshares targeting Omnath, Locus of Rage"

func look52Window(t *testing.T) (*Policy, *state, []targetRef, *protocol.CardView) {
	t.Helper()
	in := loadWindow(t, "look52-swords-at-omnath")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	for _, m := range in.Moves {
		if m.Label == swordsAtOmnath {
			cp := decode[castParams](m.Params)
			return p, st, cp.Targets, st.castCard(cp)
		}
	}
	t.Fatal("no Swords at Omnath in the window")
	return nil, nil, nil, nil
}

// TestSwordsAtALethalAttackerIsCast: the kill turns 15 after the chump
// into 10 against 12 life, so Swords goes at an attacker.
func TestSwordsAtALethalAttackerIsCast(t *testing.T) {
	in := loadWindow(t, "look52-swords-at-omnath")
	got := decideLabel(t, DefaultConfig(), in)
	if !strings.HasPrefix(got, "Cast Swords to Plowshares targeting ") {
		t.Fatalf("chose %q, want Swords to Plowshares at an attacker", got)
	}
	if strings.HasSuffix(got, "Siege-Gang Commander") || strings.HasSuffix(got, "Bloodghast") || strings.HasSuffix(got, "Cat Warrior") {
		t.Errorf("chose %q, a creature that isn't attacking", got)
	}
}

// TestSwordsEntryRemovesTheAttacker: Swords' own entry (its life back)
// makes Omnath a removed attacker, and the big-hit credit is the save.
func TestSwordsEntryRemovesTheAttacker(t *testing.T) {
	p, st, targets, card := look52Window(t)
	entry := entryAt(card.Purpose, 0)
	if entry == nil || entry.Returns == nil || !entry.Returns.LifeEqualToPower || entry.Exiles {
		t.Fatalf("Swords' entry is %+v; the window no longer shows #10429's shape", entry)
	}
	entryOf := func(targetRef) *protocol.TargetPurposeView { return entry }
	if got := p.removedAttackers(st, targets, entryOf, card); len(got) != 1 {
		t.Fatalf("removed attackers %v, want Omnath", got)
	}
	if got := p.attackerRemovalSave(st, targets, entryOf, card); got < shieldLethalSave {
		t.Errorf("attacker save %.2f, want at least shieldLethalSave (%.2f)", got, shieldLethalSave)
	}
}

// TestReturnRemovesReadsTheDestroy: a destroy with a land back (Assassin's
// Trophy) doesn't remove an indestructible attacker; an exile does.
func TestReturnRemovesReadsTheDestroy(t *testing.T) {
	land := &protocol.TargetPurposeView{Returns: &protocol.TargetReturnView{Lands: 1}}
	plain := &protocol.CardView{Name: "Attacker"}
	tough := &protocol.CardView{Name: "Attacker", Abilities: []string{"Indestructible"}}
	trophy := &protocol.CardView{Name: "Assassin's Trophy", Purpose: &protocol.PurposeView{}}
	path := &protocol.CardView{Name: "Path to Exile", Purpose: &protocol.PurposeView{RemovesByExile: true}}
	if !returnRemoves(land, plain, trophy) {
		t.Error("Trophy doesn't remove a plain attacker")
	}
	if returnRemoves(land, tough, trophy) {
		t.Error("Trophy removes an indestructible attacker")
	}
	if !returnRemoves(land, tough, path) {
		t.Error("Path doesn't remove an indestructible attacker")
	}
	if returnRemoves(&protocol.TargetPurposeView{Returns: &protocol.TargetReturnView{Lands: 1}, Damage: 2}, plain, path) {
		t.Error("an entry with damage is read as a return alone")
	}
	if returnRemoves(nil, plain, path) || returnRemoves(&protocol.TargetPurposeView{}, plain, path) {
		t.Error("an entry with no return removes the attacker")
	}
}
