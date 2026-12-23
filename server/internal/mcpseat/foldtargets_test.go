package mcpseat

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const stripLabel = "Strip Mine: {T}, Sacrifice this land: Destroy target land."

// stripBoard is a seat with a Strip Mine over n distinct lands, two of
// three of them the opponent's, and its moves: a pass, its mana, and one
// destroy per land. The lands' ids come back in list order.
func stripBoard(f *fakeServer, n int) (protocol.GameView, uuid.UUID, []legal.Move, []string) {
	v := activeView(f)
	mine := uuid.New()
	lt := &protocol.LegalTargetsView{Min: 1, Max: 1, Label: "target land"}
	v.Battlefield.Cards = []protocol.CardView{{InstanceID: mine.String(), Name: "Strip Mine", TypeLine: "Land",
		Owner: f.playerID.String(), Controller: f.playerID.String()}}
	moves := []legal.Move{f.pass(), f.mana(mine)}
	for i := range n {
		ctl := f.oppID.String()
		if i%3 == 0 {
			ctl = f.playerID.String()
		}
		c := protocol.CardView{InstanceID: uuid.NewString(), Name: fmt.Sprintf("Land %02d", i), TypeLine: "Land", Owner: ctl, Controller: ctl}
		v.Battlefield.Cards = append(v.Battlefield.Cards, c)
		lt.Cards = append(lt.Cards, c.InstanceID)
		moves = append(moves, activateAt(f, mine, stripLabel+" targeting "+c.Name, nil, map[string]any{"kind": "card", "id": c.InstanceID}))
	}
	v.Battlefield.Cards[0].ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, LegalTargets: lt}}
	return v, mine, moves, lt.Cards
}

// activateAt is one activation of source's ability 0, with extra params.
func activateAt(f *fakeServer, source uuid.UUID, label string, extra map[string]any, ts ...map[string]any) legal.Move {
	p := map[string]any{"source_card_id": source, "ability_index": 0}
	if len(ts) > 0 {
		p["targets"] = ts
	}
	for k, x := range extra {
		p[k] = x
	}
	return legal.Move{Type: legal.TypeActivateAbility, Player: f.playerID, Kind: legal.KindActivate, Label: label, Source: source, Params: mustJSON(p)}
}

// #7571: a Strip Mine over fourteen distinct lands is one row that counts
// them, and the agent can still aim it at any of them.
func TestAnAbilityWithManyTargetsIsOneRow(t *testing.T) {
	f := newFakeServer(t)
	s := newTestSeat(t, nil)
	joinFake(t, f, s)
	v, mine, moves, lands := stripBoard(f, 14)
	f.setState(v, moves, false)
	tok, text := decisionWindow(t, s)

	want := "  2: " + stripLabel + " [14 targets, you choose: legal_moves(targets_for: 2) lists them, act(move: 2, targets: …) picks]\n"
	if !strings.Contains(text, want) || strings.Count(text, "Destroy target land") != 1 {
		t.Fatalf("want one row %q:\n%s", want, text)
	}

	// The row names no target, so act on it alone sends nothing and says
	// what to do. So does any other number the row stands for.
	for _, n := range []int{2, 9} {
		r, _ := s.Act(context.Background(), ActInput{Window: tok, Move: n})
		if !r.IsError || !strings.Contains(r.Text, "nothing was sent") || !strings.Contains(r.Text, fmt.Sprintf("legal_moves(targets_for: %d)", n)) {
			t.Errorf("act(move: %d) with no target: %s", n, r.Text)
		}
	}
	if n := f.actionCount(); n != 0 {
		t.Fatalf("%d actions sent for a row with no target chosen", n)
	}

	r, _ := s.LegalMoves(context.Background(), LegalMovesInput{TargetsFor: ptr(2)})
	for i, id := range lands {
		if !strings.Contains(r.Text, fmt.Sprintf("Land %02d [%s]", i, id)) {
			t.Errorf("targets_for does not list land %d:\n%s", i, r.Text)
		}
		if !reaches(&v, moves[2], moves[2+i]) {
			t.Errorf("the row cannot be aimed at land %d", i)
		}
	}

	// Asked for by card or by text, the moves are listed one by one, and
	// then their numbers are answers again.
	for _, in := range []LegalMovesInput{{Match: "strip mine"}, {Card: mine.String()}} {
		f.mu.Lock()
		f.sourceMoves = map[string][]legal.Move{mine.String(): moves[1:]}
		f.mu.Unlock()
		if r, _ = s.LegalMoves(context.Background(), in); strings.Count(r.Text, "Destroy target land. targeting Land ") != len(lands) {
			t.Errorf("legal_moves(%+v) does not list each land:\n%s", in, r.Text)
		}
	}
	s.mu.Lock()
	why := s.win.aimless(9, nil)
	s.mu.Unlock()
	if why != nil {
		t.Errorf("a number listed with its target is refused: %s", why)
	}

	r, _ = s.Act(context.Background(), ActInput{Window: tok, Move: 2, Targets: []TargetPick{{IDs: []string{lands[11]}}}})
	if !strings.Contains(r.Text, "status: accepted") {
		t.Fatalf("act: %s", r.Text)
	}
	if got := moveTargets(legal.Move{Params: f.lastAction().Params}); len(got) != 1 || got[0].ID != lands[11] {
		t.Errorf("sent targets %+v; want land 11 %s", got, lands[11])
	}
}

// A handful of targets is written out, and so is a spell however many it
// has: #4737 fetches a cut removal spell in full to show each one.
func TestAHandfulOfTargetsAndASpellAreWrittenOut(t *testing.T) {
	f := newFakeServer(t)
	for n, rows := range map[int]int{3: 3, foldTargetsOver: foldTargetsOver, foldTargetsOver + 1: 1} {
		v, _, moves, _ := stripBoard(f, n)
		text := renderMoves(&v, &window{me: f.playerID.String(), moves: moves}, "")
		if got := strings.Count(text, "Destroy target land"); got != rows {
			t.Errorf("%d targets take %d rows; want %d:\n%s", n, got, rows, text)
		}
	}
	v, spell, ids := removalBoard(f, strings.Split("A B C D E F G H I J", " "))
	text := renderMoves(&v, &window{me: f.playerID.String(), moves: exileMoves(f, v, spell, ids)}, "")
	if got := strings.Count(text, "Cast Anguished Unmaking targeting"); got != len(ids) {
		t.Errorf("a spell with %d targets takes %d rows:\n%s", len(ids), got, text)
	}
}

// Everything but the targets still tells two rows apart: the creature a
// sacrifice outlet eats, and the mode. Two target clauses are one row that
// counts both. A move that names no target, or divides an amount among
// them (which act cannot re-aim), keeps its line.
func TestATargetRowKeepsApartWhatIsNotATarget(t *testing.T) {
	f := newFakeServer(t)
	v, src, _, lands := stripBoard(f, 8)
	at := func(ids ...string) []map[string]any {
		var out []map[string]any
		for slot, id := range ids {
			out = append(out, map[string]any{"kind": "card", "id": id, "slot": slot})
		}
		return out
	}
	name := func(i int) string { return fmt.Sprintf("Land %02d", i) }
	var moves []legal.Move
	for i, id := range lands {
		for _, food := range []string{"Elf", "Goblin"} {
			moves = append(moves, activateAt(f, src, "Outlet: Zap sacrificing "+food+" targeting "+name(i), map[string]any{"sacrifice_ids": []string{food}}, at(id)...))
		}
		for mode, text := range []string{"Destroy it", "Untap it"} {
			moves = append(moves, activateAt(f, src, "Charm ("+text+") targeting "+name(i), map[string]any{"modes": []int{mode}}, at(id)...))
		}
		moves = append(moves, activateAt(f, src, "Split damage targeting "+name(i), map[string]any{"distribution": map[string]int{id: 2}}, at(id)...))
	}
	moves = append(moves, activateAt(f, src, "Outlet: Zap sacrificing Elf", map[string]any{"sacrifice_ids": []string{"Elf"}}))
	text := renderMoves(&v, &window{me: f.playerID.String(), moves: moves}, "")
	for _, want := range []string{
		`Outlet: Zap sacrificing Elf \[8 targets, `, `Outlet: Zap sacrificing Goblin \[8 targets, `,
		`Charm \(Destroy it\) \[8 targets, `, `Charm \(Untap it\) \[8 targets, `, `Outlet: Zap sacrificing Elf\n`,
	} {
		if n := len(regexp.MustCompile(want).FindAllString(text, -1)); n != 1 {
			t.Errorf("%d rows match %q; want 1:\n%s", n, want, text)
		}
	}
	if n := strings.Count(text, "Split damage targeting"); n != len(lands) {
		t.Errorf("%d lines for a divided amount; want %d:\n%s", n, len(lands), text)
	}

	v.Battlefield.Cards[0].ActivatedAbilities = []protocol.ActivatedAbilityView{{Clauses: []protocol.LegalTargetsView{
		{Min: 1, Max: 1, Cards: lands[:4]}, {Min: 1, Max: 1, Cards: lands[4:]}}}}
	moves = nil
	for i := range 4 {
		for j := 4; j < 8; j++ {
			moves = append(moves, activateAt(f, src, "Swap targeting "+name(i)+" and "+name(j), nil, at(lands[i], lands[j])...))
		}
	}
	text = renderMoves(&v, &window{me: f.playerID.String(), moves: moves}, "")
	if !strings.Contains(text, "  0: Swap [4 + 4 targets in 2 slots, ") || strings.Count(text, "Swap") != 1 {
		t.Errorf("two clauses are not one row:\n%s", text)
	}
}

// The row counts targets_for's candidates, which the enumerator's cut does
// not reach. A target the view does not offer for the ability cannot be
// picked on the row, so then nothing folds.
func TestATargetRowNeverHidesATargetItCannotReach(t *testing.T) {
	f := newFakeServer(t)
	v, _, moves, lands := stripBoard(f, 20)
	text := renderMoves(&v, &window{me: f.playerID.String(), moves: moves[:14]}, "")
	if !strings.Contains(text, stripLabel+" [20 targets, ") {
		t.Errorf("twelve of twenty listed, and the row does not count twenty:\n%s", text)
	}
	v.Battlefield.Cards[0].ActivatedAbilities[0].LegalTargets.Cards = lands[1:]
	text = renderMoves(&v, &window{me: f.playerID.String(), moves: moves}, "")
	if n := strings.Count(text, "Destroy target land"); n != len(lands) {
		t.Errorf("%d rows; Land 00 is only reachable from its own, so want all %d:\n%s", n, len(lands), text)
	}
}

// A fetched card is held to the line budget by the rows it will take, so a
// cut Strip Mine takes none of the budget from the card after it.
func TestAFoldedAbilityTakesNoLineBudget(t *testing.T) {
	f := newFakeServer(t)
	v, _, moves, _ := stripBoard(f, 2*expandLineBudget)
	fd := newFolder(&v, f.playerID.String(), newNameWrapper(&v))
	if n := fd.lines(moves[1:]); n != 2 {
		t.Errorf("the mana and the destroy row take %d lines; want 2", n)
	}
}
