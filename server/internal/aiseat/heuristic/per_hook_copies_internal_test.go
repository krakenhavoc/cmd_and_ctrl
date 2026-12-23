package heuristic

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// per_hook_copies_internal_test.go is #7383: on a big board the bot
// copied the battlefield once per hook of a window whenever a computed
// mana row was on it, and lowered every card's type line into a new
// string for each isCreature and isLand. Neither may change an answer.

// Every hook of one window builds its state from the same view; with a
// computed row on the board they share one copy of it, which is still
// not the caller's.
func TestTheHooksOfOneWindowShareOneComputedManaCopy(t *testing.T) {
	me := uuid.New()
	v := planSeatView(me, []protocol.CardView{
		tronPiece("Urza's Tower", "Tower", "{C}{C}{C}"),
		tronPiece("Urza's Mine", "Mine", "{C}{C}"),
		tronPiece("Urza's Power Plant", "Power-Plant", "{C}{C}"),
	})
	p := New()
	in := aiseat.Input{Seat: me, View: v}
	a, b := p.newState(in), p.newState(in)
	if &a.view.Battlefield.Cards[0] == &v.Battlefield.Cards[0] {
		t.Fatal("the state reads the caller's battlefield; the computed rows were not copied")
	}
	if &a.view.Battlefield.Cards[0] != &b.view.Battlefield.Cards[0] {
		t.Error("two hooks of one window each copied the battlefield; they should share one copy")
	}
	if got := b.manaSources(); got != 7 {
		t.Errorf("the shared copy counts %d mana sources, want 7", got)
	}
	for _, c := range v.Battlefield.Cards {
		if c.ManaAbilities[0].Produced != "" {
			t.Errorf("%s: the policy wrote produced %q into the caller's view", c.Name, c.ManaAbilities[0].Produced)
		}
	}

	// The next window's view is a new board: it is read afresh, even
	// when it holds the same cards.
	next := v
	next.Battlefield.Cards = append([]protocol.CardView(nil), v.Battlefield.Cards[:2]...)
	c := p.newState(aiseat.Input{Seat: me, View: next})
	if len(c.view.Battlefield.Cards) != 2 || c.manaSources() != 5 {
		t.Errorf("a new view was answered from the old copy: %d cards, %d sources, want 2 and 5",
			len(c.view.Battlefield.Cards), c.manaSources())
	}
	if &c.view.Battlefield.Cards[0] == &a.view.Battlefield.Cards[0] {
		t.Error("a new view shares the previous view's copy")
	}
}

// lowerContains answers exactly what strings.Contains(strings.ToLower(s), t)
// did, for type lines and for the strings that make ToLower interesting:
// a Kelvin sign and a dotted capital I lower to ASCII, an invalid byte
// becomes U+FFFD, and a line can outgrow the stack buffer.
func TestLowerContainsIsToLowerThenContains(t *testing.T) {
	old := func(s, t string) bool { return strings.Contains(strings.ToLower(s), t) }
	lines := []string{
		"", "Creature", "Legendary Creature — Human Wizard", "Basic Land — Forest",
		"Artifact Land", "Enchantment Creature — God", "LAND", "Kindred Instant — Faerie",
		"\u212Aithkin", "\u0130sland", "Cre\xffature", "\uFFFD", "Land\xe2\x80",
		strings.Repeat("Legendary Artifact Creature — ", 12) + "Land",
	}
	words := []string{"creature", "land", "human", "kithkin", "i\u0307sland", "\uFFFD", "Creature", "", "e — h", "artifact creature"}
	for _, s := range lines {
		for _, w := range words {
			if got, want := lowerContains(s, w), old(s, w); got != want {
				t.Errorf("lowerContains(%q, %q) = %v, strings.ToLower then Contains says %v", s, w, got, want)
			}
		}
	}
	r := rand.New(rand.NewPCG(7383, 1))
	alphabet := []rune("aAzZ —\u212A\u0130\u00C9\u00E9ÆæΣσςİıẞß\uFFFD")
	for range 20000 {
		var s, w []rune
		for range r.IntN(12) {
			s = append(s, alphabet[r.IntN(len(alphabet))])
		}
		for range r.IntN(3) {
			w = append(w, alphabet[r.IntN(len(alphabet))])
		}
		ss, ws := string(s), strings.ToLower(string(w))
		if r.IntN(8) == 0 {
			ss += "\xff"
		}
		if got, want := lowerContains(ss, ws), old(ss, ws); got != want {
			t.Fatalf("lowerContains(%q, %q) = %v, strings.ToLower then Contains says %v", ss, ws, got, want)
		}
	}
}

// isCreature and isLand allocate nothing for a type line that fits the
// buffer.
func TestIsTypeAllocatesNothing(t *testing.T) {
	c := &protocol.CardView{TypeLine: "Legendary Artifact Creature — Human Soldier"}
	if n := testing.AllocsPerRun(200, func() {
		if !isCreature(c) || isLand(c) {
			t.Fatal("wrong answer")
		}
	}); n != 0 {
		t.Errorf("isCreature and isLand allocate %.0f times a call, want 0", n)
	}
}
