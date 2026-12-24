package mcpseat

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/boardtext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// foldtargets.go — #7571: one ability with many targets is one row of the
// window's list.
//
// fold.go folds identical permanents, and a late Commander board has
// mostly distinct lands. So a Strip Mine listed a row for each of them in
// every window its controller got: 30% of one game's decision text, for an
// ability that was never used. The row says how many targets there are, how
// to list them (legal_moves(targets_for)) and how to pick one (act's
// targets), both of which #2276 already had.

// foldTargetsOver is how many rows one ability may take before they become
// one. A handful reads better written out, and picking from a folded row
// costs the agent one more call.
const foldTargetsOver = 6

// foldsTargets says which moves may share a row. An activated ability sits
// on the battlefield and is offered again in every window until it is used,
// so its rows repeat for the whole game. A spell stays written out: what it
// can hit is usually the question the window asks, and it is gone once cast
// (#4737 fetches a cut spell in full to show just that). So does a prompt,
// which has to be answered now.
func foldsTargets(m legal.Move) bool { return m.Type == legal.TypeActivateAbility }

// targetRow is one row that stands for every move of an ability that
// differs only in its targets.
type targetRow struct {
	bare  legal.Move // the first of them, naming no target
	moves []int      // all of them, indices into the list; moves[0] is the row's number
}

// targetRows is the rows to write in place of a card's moves idx, by the
// index of the move each one is written at. idx is what fold.go left, so
// identical permanents count once.
//
// Two moves share a row only when everything else about them is the same:
// the ability, its modes, its X, what it costs and every note on the line.
// So each mode of a modal ability has a row of its own, and so has each
// creature a sacrifice outlet can eat. And only when picking its targets
// on the row's move makes exactly that move (reaches), so nothing the list
// held is out of the agent's reach. A move that names no target ("up to
// one"), or divides an amount among them, keeps its own line.
func (f *folder) targetRows(moves []legal.Move, idx []int) map[int]targetRow {
	groups := map[string]*targetRow{}
	var order []string
	for _, i := range idx {
		bare, ok := f.withoutTargets(moves[i])
		if !ok {
			continue
		}
		k := bare.Type + "\x00" + string(bare.Kind) + "\x00" + bare.Player.String() + "\x00" + bare.Source.String() +
			"\x00" + string(bare.Params) + "\x00" + moveLine(0, bare, f.v, f.me, f.nw)
		g := groups[k]
		if g == nil {
			g = &targetRow{bare: bare}
			groups[k] = g
			order = append(order, k)
		}
		g.moves = append(g.moves, i)
	}
	rows := map[int]targetRow{}
	for _, k := range order {
		g := groups[k]
		if len(g.moves) <= foldTargetsOver || slices.ContainsFunc(g.moves, func(i int) bool {
			return !reaches(f.v, moves[g.moves[0]], moves[i])
		}) {
			continue
		}
		rows[g.moves[0]] = *g
	}
	return rows
}

// withoutTargets is a move with its targets taken out of its params and
// its label, or false for a move that may not share a row. The label is
// the server's text, so only the exact words it writes for these targets
// (legal's targetLabel) come out of it. A target the seat would name
// otherwise, such as a face-down permanent, keeps its own line.
func (f *folder) withoutTargets(m legal.Move) (legal.Move, bool) {
	ts := moveTargets(m)
	if !foldsTargets(m) || len(ts) == 0 {
		return m, false
	}
	names := make([]string, len(ts))
	for i, t := range ts {
		if p := seatByID(f.v, t.ID); p != nil {
			names[i] = p.Name
		} else if c, _ := findCard(f.v, t.ID); c != nil {
			names[i] = boardtext.CardName(c)
		} else {
			return m, false
		}
	}
	words := " targeting " + strings.Join(names, " and ")
	at := strings.LastIndex(m.Label, words)
	if at < 0 {
		return m, false
	}
	m.Label = m.Label[:at] + m.Label[at+len(words):]
	m.Params = json.RawMessage(sansTargets(m))
	return m, true
}

// reaches reports whether act on the move row, with m's targets as its
// picks, sends m.
func reaches(v *protocol.GameView, row, m legal.Move) bool {
	want := moveTargets(m)
	picks := make([]TargetPick, len(want))
	for i, t := range want {
		picks[i] = TargetPick{Slot: t.Slot, Mode: t.Mode, IDs: []string{t.ID}}
	}
	params, err := applyTargets(v, row, row.Params, picks)
	return err == nil && slices.Equal(moveTargets(legal.Move{Params: params}), want)
}

// line is the row as the window prints it. It counts what
// legal_moves(targets_for) lists: the server's whole legal set where the
// view states it, even when the enumerator cut the card's moves.
func (r targetRow) line(f *folder, w *window) string {
	n := r.moves[0]
	clauses := moveClauses(f.v, w.moves[n])
	if len(clauses) == 0 {
		clauses = unionClauses(f.v, w, w.moves[n])
	}
	counts := make([]string, len(clauses))
	for i, c := range clauses {
		counts[i] = strconv.Itoa(len(c.Players) + len(c.Cards))
	}
	what := strings.Join(counts, " + ") + " targets"
	if len(counts) > 1 {
		what += fmt.Sprintf(" in %d slots", len(counts))
	}
	return strings.TrimSuffix(moveLine(n, r.bare, f.v, f.me, f.nw), "\n") +
		fmt.Sprintf(" [%s, you choose: legal_moves(targets_for: %d) lists them, act(move: %d, targets: …) picks]\n", what, n, n)
}

// targetRowLines is what a card's folded rows print, by move index: the
// row's own line at its first move and "" at the others. lines and under
// are fold.go's split of the card's moves idx. With fold false it folds
// nothing. Either way it records which moves the agent is now shown with
// no target named (window.folded).
func (w *window) targetRowLines(f *folder, idx, lines []int, under map[int][]int, fold bool) map[int]string {
	for _, i := range idx {
		delete(w.folded, i)
	}
	if !fold {
		return nil
	}
	out := map[int]string{}
	for n, r := range f.targetRows(w.moves, lines) {
		if w.folded == nil {
			w.folded = map[int]bool{}
		}
		for _, i := range r.moves {
			out[i] = ""
			w.folded[i] = true
			for _, same := range under[i] {
				w.folded[same] = true
			}
		}
		out[n] = r.line(f, w)
	}
	return out
}

// aimless is why act may not send move n as it stands, or nil. The agent
// last saw the move only in a row that names no target, and named none
// itself, so sending it would aim it at a target nobody chose. Listing the
// moves one by one, by card or by match, shows it the targets.
func (w *window) aimless(n int, targets []TargetPick) error {
	if !w.folded[n] || len(targets) > 0 {
		return nil
	}
	return fmt.Errorf("move %d has several targets and you named none, so nothing was sent. "+
		"legal_moves(targets_for: %d) lists them; then act(window: %q, move: %d, targets: [{\"slot\": 0, \"ids\": [\"<id>\"]}])",
		n, n, w.token, n)
}
