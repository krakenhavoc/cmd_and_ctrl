package heuristic

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// perf9_internal_test.go pins two reads the perf9 lane made cheaper on
// big boards (#3615): a type check that lowers the type line without
// building a new string, and one computed-mana copy of a view's
// battlefield shared by every state the policy builds from that view.
// Both must answer exactly as before.

func TestIsTypeMatchesLoweredContains(t *testing.T) {
	lines := []string{
		"", "Land", "Basic Land — Forest", "Legendary Creature — Human Wizard",
		"Land — Urza's Power-Plant", "ARTIFACT CREATURE — GOLEM", "Enchantment — Aura",
		"Legendary Planeswalker — Nissa", "Kindred Instant — Elf",
		"\u212A", "\u0130stanbul Creature", "\u01C5 Land", "\u00C4rtifact", "Cr\xffeature",
		"\xff\xfe", "Creature \uFFFD", strings.Repeat("Legendary Snow Artifact Creature — ", 6) + "Construct",
		"Ελληνικά Creature", "Σ Land",
	}
	subs := []string{"creature", "land", "artifact", "aura", "k", "i", "\u0069\u0307", "\uFFFD",
		"ä", "LAND", "", "power-plant", "σ", "ς", "human", "elf", "construct", "wizard"}
	for _, line := range lines {
		c := &protocol.CardView{TypeLine: line}
		for _, sub := range subs {
			want := strings.Contains(strings.ToLower(line), sub)
			if got := isType(c, sub); got != want {
				t.Errorf("isType(%q, %q) = %v, want %v", line, sub, got, want)
			}
		}
	}
}

func TestIsTypeDoesNotAllocate(t *testing.T) {
	c := &protocol.CardView{TypeLine: "Legendary Artifact Creature — Phyrexian Construct"}
	if n := testing.AllocsPerRun(100, func() {
		_ = isCreature(c)
		_ = isLand(c)
	}); n != 0 {
		t.Errorf("isCreature and isLand allocate %v times a call, want 0", n)
	}
}

func TestComputedManaBattlefieldIsSharedAcrossOneView(t *testing.T) {
	me := uuid.New()
	v := planSeatView(me, []protocol.CardView{
		tronPiece("Urza's Tower", "Tower", "{C}{C}{C}"),
		tronPiece("Urza's Mine", "Mine", "{C}{C}"),
		tronPiece("Urza's Power Plant", "Power-Plant", "{C}{C}"),
	})
	p := New()
	in := aiseat.Input{Seat: me, View: v}
	a := p.newState(in).view.Battlefield.Cards
	b := p.newState(in).view.Battlefield.Cards
	if len(a) != 3 || len(b) != 3 {
		t.Fatalf("battlefield sizes %d and %d, want 3", len(a), len(b))
	}
	if &a[0] != &b[0] {
		t.Errorf("two states from one view copied the battlefield twice; want one shared copy")
	}
	if cap(a) != len(a) {
		t.Errorf("shared copy has spare capacity %d > %d: an append could write into another state's board", cap(a), len(a))
	}
	if &a[0] == &v.Battlefield.Cards[0] {
		t.Fatalf("the computed board is the view's own slice")
	}
	if got := a[0].ManaAbilities[0].Produced; got != "{C}{C}{C}" {
		t.Errorf("Tower reads %q, want {C}{C}{C}", got)
	}
	if got := v.Battlefield.Cards[0].ManaAbilities[0].Produced; got != "" {
		t.Errorf("the handed view was written: Tower's produced = %q", got)
	}
	if got := p.newState(in).manaSources(); got != 7 {
		t.Errorf("manaSources = %d, want 7", got)
	}

	// A new view (as every rebuild is) is read afresh, even with the
	// same length: one Tower piece now makes only one.
	w := planSeatView(me, []protocol.CardView{
		tronPiece("Urza's Tower", "Tower", "{C}"),
		tronPiece("Urza's Mine", "Mine", "{C}"),
		tronPiece("Urza's Power Plant", "Power-Plant", "{C}"),
	})
	c := p.newState(aiseat.Input{Seat: me, View: w}).view.Battlefield.Cards
	if &c[0] == &a[0] {
		t.Fatalf("a different view was answered from the last view's copy")
	}
	if got := c[0].ManaAbilities[0].Produced; got != "{C}" {
		t.Errorf("new view's Tower reads %q, want {C}", got)
	}
	if got := p.newState(aiseat.Input{Seat: me, View: w}).manaSources(); got != 3 {
		t.Errorf("new view: manaSources = %d, want 3", got)
	}
	// And the first view, handed again, still reads as it did.
	if got := p.newState(in).manaSources(); got != 7 {
		t.Errorf("first view again: manaSources = %d, want 7", got)
	}

	// A board with no computed row is the view's own slice, as before.
	plain := planSeatView(me, []protocol.CardView{{Name: "Forest", TypeLine: "Basic Land — Forest"}})
	d := p.newState(aiseat.Input{Seat: me, View: plain}).view.Battlefield.Cards
	if &d[0] != &plain.Battlefield.Cards[0] {
		t.Errorf("a board with no computed row was copied")
	}
}
