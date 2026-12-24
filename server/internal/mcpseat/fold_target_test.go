package mcpseat

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func horror(f *fakeServer) protocol.CardView {
	return protocol.CardView{InstanceID: uuid.NewString(), Name: "Hullbreaker Horror", TypeLine: "Creature — Kraken Horror", Power: 7, Toughness: 8,
		Owner: f.oppID.String(), Controller: f.oppID.String(), AttackingTarget: f.playerID.String()}
}

// #7599: two Hullbreaker Horrors attack and one is blocked by a Pest. The
// second Pest's block of either is a different move, on a line of its own
// that says which Horror is blocked already.
func TestABlockedAndAnUnblockedAttackerDoNotFold(t *testing.T) {
	f := newFakeServer(t)
	s := newTestSeat(t, nil)
	joinFake(t, f, s)
	me := f.playerID.String()
	v := activeView(f)
	v.Turn.Step = "declare_blockers"
	azula := protocol.CardView{InstanceID: uuid.NewString(), Name: "Fire Lord Azula", TypeLine: "Creature — Human Noble", Power: 4, Toughness: 4,
		Owner: f.oppID.String(), Controller: f.oppID.String(), AttackingTarget: me}
	h1, h2 := horror(f), horror(f)
	blocking := pest(me, func(c *protocol.CardView) { c.BlockingTarget = h1.InstanceID })
	free := pest(me, nil)
	v.Battlefield.Cards = []protocol.CardView{azula, h1, h2, blocking, free}
	f.setState(v, []legal.Move{
		blockMove(f, free.InstanceID, azula.InstanceID, "Block Fire Lord Azula with Pest"),
		blockMove(f, free.InstanceID, h1.InstanceID, "Block Hullbreaker Horror with Pest"),
		blockMove(f, free.InstanceID, h2.InstanceID, "Block Hullbreaker Horror with Pest"),
		{Type: legal.TypeFinishBlocks, Player: f.playerID, Kind: legal.KindFinishBlocks, Label: "Done blocking", AlwaysLegal: true},
	}, false)
	_, text := decisionWindow(t, s)
	want := "  0: Block Fire Lord Azula with Pest\n" +
		"  1: Block Hullbreaker Horror (already blocked by Pest) with Pest (attacker [" + h1.InstanceID + "])\n" +
		"  2: Block Hullbreaker Horror with Pest (attacker [" + h2.InstanceID + "])\n"
	if !strings.Contains(text, want) {
		t.Errorf("want:\n%s\nin:\n%s", want, text)
	}
	r, _ := s.LegalMoves(context.Background(), LegalMovesInput{Match: "Block Hullbreaker"})
	if !strings.Contains(r.Text, "  1: Block Hullbreaker Horror (already blocked by Pest) with Pest") || !strings.Contains(r.Text, "  2: Block Hullbreaker Horror with Pest") {
		t.Errorf("match does not tell the two apart:\n%s", r.Text)
	}

	// With neither blocked they are alike, and fold.
	v.Battlefield.Cards[3].BlockingTarget = ""
	w := &window{me: me, moves: []legal.Move{
		blockMove(f, free.InstanceID, h1.InstanceID, "Block Hullbreaker Horror with Pest"),
		blockMove(f, free.InstanceID, h2.InstanceID, "Block Hullbreaker Horror with Pest"),
	}}
	if n, text := foldedRows(&v, w, "[and 1 more like it, each naming another identical permanent: move 1]"); n != 1 {
		t.Errorf("two alike attackers did not fold:\n%s", text)
	}

	// #7581's fold: three identical free Pests, one Horror blocked. Each
	// Horror's blocks are one row, and the two rows are never one.
	v.Battlefield.Cards = []protocol.CardView{h1, h2, blocking, free, pest(me, nil), pest(me, nil)}
	w.moves = nil
	for _, b := range v.Battlefield.Cards[3:] {
		for _, a := range v.Battlefield.Cards[:2] {
			w.moves = append(w.moves, blockMove(f, b.InstanceID, a.InstanceID, "Block Hullbreaker Horror with Pest"))
		}
	}
	text = renderMoves(&v, w)
	for _, want := range []string{
		"  0: Block Hullbreaker Horror (already blocked by Pest) with Pest (attacker [" + h1.InstanceID + "]) [and 2 more like it, each with another identical creature: moves 2, 4]\n",
		"  1: Block Hullbreaker Horror with Pest (attacker [" + h2.InstanceID + "]) [and 2 more like it, each with another identical creature: moves 3, 5]\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("want %q in:\n%s", want, text)
		}
	}
	if n := strings.Count(text, "Block Hullbreaker"); n != 2 {
		t.Errorf("%d rows, want 2:\n%s", n, text)
	}
}

// A block's line counts the creatures already there, and says it beside a
// label that does not open on the attacker's name.
func TestABlockSaysWhoAlreadyBlocks(t *testing.T) {
	f := newFakeServer(t)
	me := f.playerID.String()
	v := activeView(f)
	h := horror(f)
	on := func(c *protocol.CardView) { c.BlockingTarget = h.InstanceID }
	bear := pest(me, func(c *protocol.CardView) { c.Name, c.BlockingTargets = "Bear", []string{h.InstanceID} })
	free := pest(me, nil)
	v.Battlefield.Cards = []protocol.CardView{h, pest(me, on), pest(me, on), bear, free}
	line := func(label string) string {
		return moveLine(0, blockMove(f, free.InstanceID, h.InstanceID, label), &v, me, newNameWrapper(&v))
	}
	if got, want := line("Block Hullbreaker Horror with Pest"), "  0: Block Hullbreaker Horror (already blocked by Pest x2, Bear) with Pest\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := line("Block as required: Hullbreaker Horror with Pest"), "  0: Block as required: Hullbreaker Horror with Pest (Hullbreaker Horror is already blocked by Pest x2, Bear)\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// The same flaw elsewhere: targets the board's label does not tell apart,
// though something in the view does, fold neither on the move list nor in
// targets_for's candidates.
func TestTargetsThatDifferDoNotFold(t *testing.T) {
	f := newFakeServer(t)
	me, bob := f.playerID.String(), f.oppID.String()
	spell := uuid.New()
	for _, tc := range []struct {
		name string
		mut  func(v *protocol.GameView, c *protocol.CardView)
	}{
		{"an aura on it", func(v *protocol.GameView, c *protocol.CardView) {
			v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{InstanceID: uuid.NewString(), Name: "Rancor",
				Owner: bob, Controller: bob, AttachedTo: &protocol.TargetRefView{Kind: "card", ID: c.InstanceID}})
		}},
		{"a spell on the stack aimed at it", func(v *protocol.GameView, c *protocol.CardView) {
			v.StackItems = []protocol.StackItemView{{ID: "s", Targets: []protocol.TargetRefView{{Kind: "card", ID: c.InstanceID}}}}
		}},
		{"a trigger waiting to sacrifice it", func(v *protocol.GameView, c *protocol.CardView) {
			v.DelayedTriggers = []protocol.DelayedTriggerView{{ID: "d", At: "end", Cards: []string{c.InstanceID}}}
		}},
		{"a regeneration shield", func(_ *protocol.GameView, c *protocol.CardView) { c.RegenerationShields = 1 }},
		{"attacking somebody else", func(_ *protocol.GameView, c *protocol.CardView) { c.AttackingTarget = me }},
		{"goaded", func(_ *protocol.GameView, c *protocol.CardView) { c.GoadedBy = me }},
	} {
		v := activeView(f)
		soldier := func() protocol.CardView { return pest(bob, func(c *protocol.CardView) { c.Name = "Soldier" }) }
		v.Battlefield.Cards = []protocol.CardView{soldier(), soldier(), soldier()}
		w := &window{me: me}
		var ids []string
		for _, c := range v.Battlefield.Cards {
			ids = append(ids, c.InstanceID)
			w.moves = append(w.moves, castTargeting(f, spell, "Cast Murder targeting Soldier", map[string]any{"kind": "card", "id": c.InstanceID}))
		}
		if n, text := foldedRows(&v, w, "Cast Murder"); n != 1 {
			t.Fatalf("control: %d rows, want 1:\n%s", n, text)
		}
		tc.mut(&v, &v.Battlefield.Cards[1])
		if n, text := foldedRows(&v, w, "Cast Murder"); n != 2 {
			t.Errorf("%s: %d rows, want 2:\n%s", tc.name, n, text)
		}
		if shown, _ := newFolder(&v, me, newNameWrapper(&v)).foldCandidates(ids); len(shown) != 2 {
			t.Errorf("%s: %d candidates, want 2", tc.name, len(shown))
		}
	}
}

// What an ability could pick leaves out its own permanent, so the lists
// of two alike creatures differ. That is no difference between them.
func TestAbilityOptionsDoNotKeepAlikePermanentsApart(t *testing.T) {
	f := newFakeServer(t)
	me, bob := f.playerID.String(), f.oppID.String()
	v := activeView(f)
	a, b := pest(bob, nil), pest(bob, nil)
	sac := func(other string) []protocol.ActivatedAbilityView {
		return []protocol.ActivatedAbilityView{{Ref: "r", SacrificeLabel: "another creature", SacrificeOptions: &protocol.LegalTargetsView{Cards: []string{other}}}}
	}
	a.ActivatedAbilities, b.ActivatedAbilities = sac(b.InstanceID), sac(a.InstanceID)
	v.Battlefield.Cards = []protocol.CardView{a, b}
	alike := func() bool {
		shown, _ := newFolder(&v, me, newNameWrapper(&v)).foldCandidates([]string{a.InstanceID, b.InstanceID})
		return len(shown) == 1
	}
	if !alike() {
		t.Error("two alike creatures with a sacrifice outlet did not fold")
	}
	v.Battlefield.Cards[0].ActivatedAbilities[0].OnceUsed = true
	if alike() {
		t.Error("one has used its ability and they folded")
	}
}

// Two planeswalkers of one name that differ are two attack rows, and each
// says which one it is.
func TestAttacksAtTwoOfANameSayWhich(t *testing.T) {
	f := newFakeServer(t)
	me, bob := f.playerID.String(), f.oppID.String()
	v := attackView(f, uuid.New())
	walker := func(n int) protocol.CardView {
		return protocol.CardView{InstanceID: uuid.NewString(), Name: "Teferi", TypeLine: "Planeswalker — Teferi", Owner: bob, Controller: bob, Counters: map[string]int{"loyalty": n}}
	}
	v.Battlefield.Cards = []protocol.CardView{pest(me, nil), walker(1), walker(5)}
	w := &window{me: me, moves: attackRows(f, v.Battlefield.Cards[:1], [2]string{v.Battlefield.Cards[1].InstanceID, "Teferi"}, [2]string{v.Battlefield.Cards[2].InstanceID, "Teferi"})}
	text := renderMoves(&v, w)
	for i, c := range v.Battlefield.Cards[1:] {
		if want := []string{"  0", "  1"}[i] + ": Attack Teferi with Pest (defender [" + c.InstanceID + "])\n"; !strings.Contains(text, want) {
			t.Errorf("want %q in:\n%s", want, text)
		}
	}
}
