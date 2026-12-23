package mcpseat

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pest is one of the agent's identical untapped 1/1 tokens.
func pest(me string, mut func(*protocol.CardView)) protocol.CardView {
	c := protocol.CardView{InstanceID: uuid.NewString(), Name: "Pest", TypeLine: "Token Creature — Pest", Power: 1, Toughness: 1,
		IsToken: true, Owner: me, Controller: me}
	if mut != nil {
		mut(&c)
	}
	return c
}

// attackRows is each creature's attack at each player, in the
// enumerator's order: by creature, then by target.
func attackRows(f *fakeServer, cards []protocol.CardView, targets ...[2]string) []legal.Move {
	var out []legal.Move
	for _, c := range cards {
		for _, tg := range targets {
			out = append(out, attackMove(f, uuid.MustParse(c.InstanceID), tg[0], "Attack "+tg[1]+" with "+c.Name, false))
		}
	}
	return out
}

// #7581: six identical untapped tokens and three opponents are three
// lines, and every folded move is still a move act takes.
func TestIdenticalAttackersShareOneLinePerDefender(t *testing.T) {
	f := newFakeServer(t)
	s := newTestSeat(t, nil)
	joinFake(t, f, s)
	carol, dave := uuid.New(), uuid.New()
	v := attackView(f, carol)
	v.Seats = append(v.Seats, protocol.PlayerView{ID: dave.String(), Name: "Dave", Seat: 3, Life: 40})
	me := f.playerID.String()
	for range 6 {
		v.Battlefield.Cards = append(v.Battlefield.Cards, pest(me, nil))
	}
	v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{InstanceID: uuid.NewString(), Name: "Slysloth",
		TypeLine: "Creature — Sloth", Power: 3, Toughness: 3, Owner: me, Controller: me})
	at := [][2]string{{f.oppID.String(), "Bob"}, {carol.String(), "Carol"}, {dave.String(), "Dave"}}
	moves := append([]legal.Move{f.pass()}, attackRows(f, v.Battlefield.Cards, at...)...)
	f.setState(v, moves, false)
	tok, text := decisionWindow(t, s)

	want := "Pest (battlefield) [" + v.Battlefield.Cards[0].InstanceID + "]:\n" +
		"  1: Attack «Bob» with Pest [and 5 more like it, each with another identical creature: moves 4, 7, 10, 13, 16]\n" +
		"  2: Attack «Carol» with Pest [and 5 more like it, each with another identical creature: moves 5, 8, 11, 14, 17]\n" +
		"  3: Attack «Dave» with Pest [and 5 more like it, each with another identical creature: moves 6, 9, 12, 15, 18]\n" +
		"Slysloth (battlefield) ["
	if !strings.Contains(text, want) {
		t.Errorf("want:\n%s\nin:\n%s", want, text)
	}
	if n := strings.Count(text, "with Pest"); n != 3 {
		t.Errorf("%d attack rows for the Pests, want 3:\n%s", n, text)
	}
	if n := strings.Count(text, "with Slysloth"); n != 3 {
		t.Errorf("%d attack rows for Slysloth, want 3:\n%s", n, text)
	}
	// Every move the header counts is printed, or numbered in a note.
	if !strings.Contains(text, "MOVES (25)") {
		t.Errorf("the count is not the window's own:\n%s", text)
	}

	// match and card fold no attackers.
	r, _ := s.LegalMoves(context.Background(), LegalMovesInput{Match: "with Pest"})
	if n := strings.Count(r.Text, "with Pest\n"); n != 18 {
		t.Errorf("match listed %d Pest attacks, want 18:\n%s", n, r.Text)
	}
	if r, _ := s.Act(context.Background(), ActInput{Window: tok, Move: 14}); !strings.Contains(r.Text, "status: accepted") {
		t.Fatalf("act: %s", r.Text)
	}
	if a := string(f.lastAction().Params); !strings.Contains(a, v.Battlefield.Cards[4].InstanceID) || !strings.Contains(a, carol.String()) {
		t.Errorf("sent %s; want move 14, the fifth Pest at Carol", a)
	}
}

// foldedRows renders a window and answers how many lines hold label.
func foldedRows(v *protocol.GameView, w *window, label string) (int, string) {
	text := renderMoves(v, w)
	return strings.Count(text, label), text
}

// Attackers that differ in anything the view shows stay on lines of their
// own: each case is two plain Pests and one that differs, so two lines.
func TestAttackersThatDifferStaySeparate(t *testing.T) {
	f := newFakeServer(t)
	me, bob, carol := f.playerID.String(), f.oppID.String(), uuid.New()
	exiled := protocol.CardView{InstanceID: uuid.NewString(), Name: "Sol Ring"}
	for _, tc := range []struct {
		name string
		mut  func(v *protocol.GameView, c *protocol.CardView)
	}{
		{"tapped (vigilance under a tap effect)", func(_ *protocol.GameView, c *protocol.CardView) { c.Tapped = true }},
		{"a counter", func(_ *protocol.GameView, c *protocol.CardView) { c.Counters = map[string]int{"+1/+1": 1} }},
		{"summoning sick with haste", func(_ *protocol.GameView, c *protocol.CardView) { c.SummoningSick = true }},
		{"damage", func(_ *protocol.GameView, c *protocol.CardView) { c.DamageMarked = 1 }},
		{"another controller", func(_ *protocol.GameView, c *protocol.CardView) { c.Controller = bob }},
		{"another owner", func(_ *protocol.GameView, c *protocol.CardView) { c.Owner = bob }},
		{"a card, not a token", func(_ *protocol.GameView, c *protocol.CardView) { c.IsToken = false }},
		{"power", func(_ *protocol.GameView, c *protocol.CardView) { c.Power = 2 }},
		{"goaded, which the board's label does not say", func(_ *protocol.GameView, c *protocol.CardView) { c.GoadedBy = bob }},
		{"a regeneration shield", func(_ *protocol.GameView, c *protocol.CardView) { c.RegenerationShields = 1 }},
		{"a keyword until end of turn", func(_ *protocol.GameView, c *protocol.CardView) { c.TemporaryKeywords = []string{"flying"} }},
		{"face down", func(_ *protocol.GameView, c *protocol.CardView) { c.FaceDown = true }},
		{"attacking already", func(_ *protocol.GameView, c *protocol.CardView) { c.AttackingTarget = bob }},
		{"an aura on it", func(v *protocol.GameView, c *protocol.CardView) {
			v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{InstanceID: uuid.NewString(), Name: "Pacifism",
				Owner: bob, Controller: bob, AttachedTo: &protocol.TargetRefView{Kind: "card", ID: c.InstanceID}})
		}},
		{"a spell on the stack aimed at it", func(v *protocol.GameView, c *protocol.CardView) {
			v.StackItems = []protocol.StackItemView{{ID: "s", Targets: []protocol.TargetRefView{{Kind: "card", ID: c.InstanceID}}}}
		}},
		{"a trigger waiting to sacrifice it", func(v *protocol.GameView, c *protocol.CardView) {
			v.DelayedTriggers = []protocol.DelayedTriggerView{{ID: "d", At: "end", Cards: []string{c.InstanceID}}}
		}},
		{"a card exiled with it", func(v *protocol.GameView, c *protocol.CardView) {
			x := exiled
			x.ExiledWith = c.InstanceID
			v.Exile.Cards = []protocol.CardView{x}
		}},
		{"paired", func(v *protocol.GameView, c *protocol.CardView) {
			v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{InstanceID: uuid.NewString(), Name: "Trusted Forcemage",
				Owner: me, Controller: me, PairedWith: c.InstanceID})
		}},
	} {
		v := attackView(f, carol)
		v.Battlefield.Cards = []protocol.CardView{pest(me, nil), pest(me, nil), pest(me, nil)}
		tokens := v.Battlefield.Cards[:3:3]
		w := &window{me: me, moves: attackRows(f, tokens, [2]string{bob, "Bob"})}
		if n, text := foldedRows(&v, w, "with Pest"); n != 1 {
			t.Fatalf("control: %d rows for three identical Pests, want 1:\n%s", n, text)
		}
		tc.mut(&v, &v.Battlefield.Cards[1])
		if n, text := foldedRows(&v, w, "with Pest"); n != 2 {
			t.Errorf("%s: %d rows, want 2:\n%s", tc.name, n, text)
		}
	}

	// A different set of defenders, or another legal move, is a difference.
	v := attackView(f, carol)
	v.Battlefield.Cards = []protocol.CardView{pest(me, nil), pest(me, nil)}
	a, b := v.Battlefield.Cards[:1], v.Battlefield.Cards[1:]
	w := &window{me: me, moves: append(attackRows(f, a, [2]string{bob, "Bob"}, [2]string{carol.String(), "Carol"}), attackRows(f, b, [2]string{bob, "Bob"})...)}
	if n, text := foldedRows(&v, w, "with Pest"); n != 3 {
		t.Errorf("different defenders: %d rows, want 3:\n%s", n, text)
	}
	w.moves = append(attackRows(f, v.Battlefield.Cards, [2]string{bob, "Bob"}),
		attackMove(f, uuid.MustParse(b[0].InstanceID), bob, "Attack Bob with Pest, exerting it", true))
	if n, text := foldedRows(&v, w, "with Pest"); n != 3 {
		t.Errorf("one can be exerted: %d rows, want 3:\n%s", n, text)
	}
	// A card whose list the server cut keeps its lines and its cut.
	w.moves = attackRows(f, v.Battlefield.Cards, [2]string{bob, "Bob"})
	w.cuts = []protocol.LegalCutView{{Source: b[0].InstanceID, Cap: "per_source", Omitted: 2}}
	if n, text := foldedRows(&v, w, "with Pest"); n != 2 || !strings.Contains(text, "2 more not listed") {
		t.Errorf("a cut card: %d rows, want 2 with the cut said:\n%s", n, text)
	}
}

// Where a creature could attack either of two identical planeswalkers, or
// block either of two identical attackers, which one it picks matters
// (one of each, or both on one), and only the creature's own header says
// which number is whose. Those rows fold their targets, as before, and
// not the creatures.
func TestRowsThatAlreadyFoldTheirTargetKeepTheirCreature(t *testing.T) {
	f := newFakeServer(t)
	me, bob := f.playerID.String(), f.oppID.String()
	v := activeView(f)
	bear := func() protocol.CardView {
		return protocol.CardView{InstanceID: uuid.NewString(), Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
			Owner: bob, Controller: bob, AttackingTarget: me}
	}
	v.Battlefield.Cards = []protocol.CardView{pest(me, nil), pest(me, nil), pest(me, nil), bear(), bear()}
	w := &window{me: me}
	for _, b := range v.Battlefield.Cards[:3] {
		for _, a := range v.Battlefield.Cards[3:] {
			w.moves = append(w.moves, blockMove(f, b.InstanceID, a.InstanceID, "Block Bear with Pest"))
		}
	}
	n, text := foldedRows(&v, w, "Block Bear with Pest [and 1 more like it, each naming another identical permanent: move ")
	if n != 3 {
		t.Errorf("%d rows that name their own creature, want 3:\n%s", n, text)
	}
}

func blockMove(f *fakeServer, blocker, attacker, label string) legal.Move {
	return legal.Move{Type: legal.TypeDeclareBlocker, Player: f.playerID, Kind: legal.KindBlock, Label: label,
		Source: uuid.MustParse(blocker), Params: mustJSON(map[string]string{"blocker": blocker, "attacker": attacker})}
}

// Identical blockers of one attacker fold the same way; a grouped block
// names its creatures, so it does not.
func TestIdenticalBlockersShareOneLinePerAttacker(t *testing.T) {
	f := newFakeServer(t)
	me, bob := f.playerID.String(), f.oppID.String()
	v := activeView(f)
	attacker := func(name string) protocol.CardView {
		return protocol.CardView{InstanceID: uuid.NewString(), Name: name, TypeLine: "Creature — Beast", Power: 4, Toughness: 4,
			Owner: bob, Controller: bob, AttackingTarget: me}
	}
	v.Battlefield.Cards = []protocol.CardView{pest(me, nil), pest(me, nil), pest(me, nil), attacker("Ogre"), attacker("Wurm")}
	w := &window{me: me, moves: []legal.Move{{Type: legal.TypeFinishBlocks, Player: f.playerID, Kind: legal.KindFinishBlocks, Label: "No blocks", AlwaysLegal: true}}}
	for _, b := range v.Battlefield.Cards[:3] {
		for _, a := range v.Battlefield.Cards[3:] {
			w.moves = append(w.moves, blockMove(f, b.InstanceID, a.InstanceID, "Block "+a.Name+" with Pest"))
		}
	}
	text := renderMoves(&v, w)
	for _, want := range []string{
		"  1: Block Ogre with Pest [and 2 more like it, each with another identical creature: moves 3, 5]\n",
		"  2: Block Wurm with Pest [and 2 more like it, each with another identical creature: moves 4, 6]\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("want %q in:\n%s", want, text)
		}
	}
	if n := strings.Count(text, "with Pest"); n != 2 {
		t.Errorf("%d block rows, want 2:\n%s", n, text)
	}

	// One of them is already blocking: it is told apart.
	v.Battlefield.Cards[0].BlockingTarget = v.Battlefield.Cards[3].InstanceID
	if n, text := foldedRows(&v, w, "with Pest"); n != 4 {
		t.Errorf("%d block rows with one Pest blocking, want 4:\n%s", n, text)
	}
	v.Battlefield.Cards[0].BlockingTarget = ""

	pair := func(a, b int) legal.Move {
		x, y, on := v.Battlefield.Cards[a].InstanceID, v.Battlefield.Cards[b].InstanceID, v.Battlefield.Cards[3].InstanceID
		return legal.Move{Type: legal.TypeDeclareBlockers, Player: f.playerID, Kind: legal.KindBlock, Label: "Block Ogre with Pest and Pest", Source: uuid.MustParse(x),
			Params: mustJSON(map[string]any{"blocks": []map[string]string{{"blocker": x, "attacker": on}, {"blocker": y, "attacker": on}}})}
	}
	w.moves = []legal.Move{pair(0, 1), pair(1, 2)}
	if n, text := foldedRows(&v, w, "  0: Block Ogre with Pest and Pest\n"); n != 1 || !strings.Contains(text, "  1: Block Ogre with Pest and Pest\n") {
		t.Errorf("grouped blocks folded across blockers:\n%s", text)
	}
}

// A creature with a move of its own beside the attack keeps it, under its
// own header.
func TestAFoldedAttackerKeepsItsOtherMoves(t *testing.T) {
	f := newFakeServer(t)
	me, bob, carol := f.playerID.String(), f.oppID.String(), uuid.New()
	v := attackView(f, carol)
	v.Battlefield.Cards = []protocol.CardView{pest(me, nil), pest(me, nil)}
	w := &window{me: me}
	for _, c := range v.Battlefield.Cards {
		w.moves = append(w.moves, attackRows(f, []protocol.CardView{c}, [2]string{bob, "Bob"})...)
		w.moves = append(w.moves, legal.Move{Type: "activate_ability", Player: f.playerID, Kind: legal.KindActivate, Label: "Sacrifice Pest: gain 1 life",
			Source: uuid.MustParse(c.InstanceID), Params: mustJSON(map[string]any{"source_card_id": c.InstanceID})})
	}
	got := renderMoves(&v, w)
	want := fmt.Sprintf("Pest (battlefield) [%s]:\n  0: Attack «Bob» with Pest [and 1 more like it, each with another identical creature: move 2]\n  1: Sacrifice Pest: gain 1 life\n"+
		"Pest (battlefield) [%s]:\n  3: Sacrifice Pest: gain 1 life\n", v.Battlefield.Cards[0].InstanceID, v.Battlefield.Cards[1].InstanceID)
	if !strings.HasSuffix(got, want) {
		t.Errorf("got:\n%s\nwant it to end:\n%s", got, want)
	}
}
