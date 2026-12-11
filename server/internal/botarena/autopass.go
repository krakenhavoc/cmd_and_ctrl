package botarena

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/mcpseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// autopass.go is #4734 slice 8, the arena measurement of ADR 0009's
// amendment of 2026-10-30 (smart auto-pass stops for a held answer only
// when the server says it answers now, `answers_now`).
//
// Every priority window a seat is given is a window a human in that
// chair would have seen. The watch reads each one twice through the smart
// pass rule at the default settings, once with the server's answers_now on
// the moves and once with it stripped (the rule as it was before the
// amendment), and puts both verdicts beside what the bot actually did
// there.
//
// The rule is mcpseat.ReadSmartPass: the MCP seat's port of
// client/src/lib/autopassDecision.ts, which mcpseat's smart_test.go and the
// browser's smartPassAgreement.test.ts both hold to the shared fixture
// internal/legal/testdata/smart_pass_agreement.json, and which
// autopass_test.go holds to it again from here. This file keeps no copy of
// the rule.
//
// "Useful" has two lenses, because no oracle knows what a player should
// have done:
//
//   - the bot lens: the heuristic seat took a response in the window (a
//     cast, an activation or a special action the old classification
//     counts as a response, outside its own sorcery window). A stop where
//     the bot passed is a false stop, and a pass where the bot responded is
//     a missed answer: smart auto-pass would have passed that window away
//     for a human.
//   - the threat lens, which does not read answers_now: an opponent's item
//     on the stack targets the seat or a permanent it controls, or a combat
//     involves it (it attacks or is attacked). A pass in such a window
//     while the seat held a response by the old classification is a
//     possible miss; a stop in a window with no threat and no matched
//     answer is a stop the amendment did not explain.
//
// The seat's own main phases with an empty stack always stop (they are the
// seat's turn, and the default stops grid ticks them), so they are counted
// as windows and stops but left out of the false-stop rate.

// AutopassKind names a window for the breakdown: where the stack is, or,
// with the stack empty, whose turn and which step.
type AutopassKind = string

// AutopassTally is one row of the breakdown.
type AutopassTally struct {
	Windows int `json:"windows"`
	// Stops and Passes are smart auto-pass's verdicts at the default
	// settings, today. OldStops is the same rule with answers_now
	// stripped from every move: the rule before the amendment.
	Stops    int `json:"stops"`
	Passes   int `json:"passes"`
	OldStops int `json:"old_stops"`
	// Acted counts windows where the bot took a response.
	Acted int `json:"acted"`
	// FalseStops: stopped and the bot took no response (own main phases
	// excluded). FalseStopsMatched is the part held by a move the server
	// marked answers_now true; the rest came from a move with no verdict.
	FalseStops        int `json:"false_stops"`
	FalseStopsMatched int `json:"false_stops_matched"`
	// Missed: passed and the bot took a response there.
	Missed int `json:"missed"`
	// ThreatMisses: passed while an opponent's item targeted the seat or
	// its permanent, or a combat involved it, and the seat held a
	// response by the old classification.
	ThreatMisses int `json:"threat_misses"`
	// QuietHolds: passed today, stopped before the amendment. The
	// windows the amendment took away.
	QuietHolds int `json:"quiet_holds"`
	// RemovedActed: a quiet hold where the bot took a response. ADR
	// 0009's acceptance bar for the amendment is that this is zero.
	RemovedActed int `json:"removed_acted"`
	// AddedStops: stopped today, passed before the amendment (rule 7's
	// new clause), and AddedActed the part the bot took a response in.
	AddedStops int `json:"added_stops"`
	AddedActed int `json:"added_acted"`
}

func (t *AutopassTally) add(o AutopassTally) {
	t.Windows += o.Windows
	t.Stops += o.Stops
	t.Passes += o.Passes
	t.OldStops += o.OldStops
	t.Acted += o.Acted
	t.FalseStops += o.FalseStops
	t.FalseStopsMatched += o.FalseStopsMatched
	t.Missed += o.Missed
	t.ThreatMisses += o.ThreatMisses
	t.QuietHolds += o.QuietHolds
	t.RemovedActed += o.RemovedActed
	t.AddedStops += o.AddedStops
	t.AddedActed += o.AddedActed
}

// AutopassReport is one game's, or a run's, measurement.
type AutopassReport struct {
	Games int `json:"games"`
	// SeatGames is Games times the seats at each table.
	SeatGames int                            `json:"seat_games"`
	Total     AutopassTally                  `json:"total"`
	ByKind    map[AutopassKind]AutopassTally `json:"by_kind"`
	// FalseStopCards counts, per false stop, each card whose move held
	// the window ("Name (answers_now true|none)"). MissedCards counts the
	// move the bot took in a missed window, the same way.
	FalseStopCards map[string]int `json:"false_stop_cards,omitempty"`
	MissedCards    map[string]int `json:"missed_cards,omitempty"`
	ThreatCards    map[string]int `json:"threat_miss_cards,omitempty"`
	// RemovedCards is the move the bot took in a window the amendment
	// stopped stopping (RemovedActed).
	RemovedCards map[string]int `json:"removed_cards,omitempty"`
}

func (r *AutopassReport) merge(o *AutopassReport) {
	if o == nil {
		return
	}
	r.Games += o.Games
	r.Total.add(o.Total)
	if r.ByKind == nil {
		r.ByKind = map[AutopassKind]AutopassTally{}
	}
	for k, v := range o.ByKind {
		t := r.ByKind[k]
		t.add(v)
		r.ByKind[k] = t
	}
	r.SeatGames += o.SeatGames
	r.FalseStopCards = addCounts(r.FalseStopCards, o.FalseStopCards)
	r.MissedCards = addCounts(r.MissedCards, o.MissedCards)
	r.ThreatCards = addCounts(r.ThreatCards, o.ThreatCards)
	r.RemovedCards = addCounts(r.RemovedCards, o.RemovedCards)
}

// autopassWatch is the observer. One per table: Observe runs on every
// seat's runner goroutine, so it locks.
type autopassWatch struct {
	mu  sync.Mutex
	rep AutopassReport
}

func newAutopassWatch(seats int) *autopassWatch {
	return &autopassWatch{rep: AutopassReport{Games: 1, SeatGames: seats, ByKind: map[AutopassKind]AutopassTally{},
		FalseStopCards: map[string]int{}, MissedCards: map[string]int{}, ThreatCards: map[string]int{}, RemovedCards: map[string]int{}}}
}

func (w *autopassWatch) report() *AutopassReport {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := w.rep
	return &out
}

// Observe implements aiseat.DecisionObserver.
func (w *autopassWatch) Observe(ev aiseat.DecisionEvent) {
	// A rejected move is decided again on the same window, and a pass the
	// stack hold threw away is decided again on the new frame: either way
	// the next event is the window's own.
	if ev.RejectErr != nil || ev.Forced == aiseat.ForcedStackChanged {
		return
	}
	win, ok := readWindow(&ev.Input.View, ev.Seat.String(), ev.Input.Moves, ev.Index)
	if !ok {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.rep.record(win)
}

// autopassWindow is one window, read.
type autopassWindow struct {
	kind    AutopassKind
	ownMain bool
	stop    bool
	oldStop bool
	matched bool
	threat  bool
	heldOld bool
	acted   bool
	// holders are the response moves that held a stop, as "Name (verdict)".
	holders []string
	// took is the move the bot took, as "Name (verdict)".
	took string
}

// readWindow reads one decision. taken is the index of the move the seat
// dispatched, or aiseat.Decline. ok is false for a frame smart auto-pass
// does not decide (no priority, or something owed first).
func readWindow(v *protocol.GameView, me string, moves []legal.Move, taken int) (autopassWindow, bool) {
	now := mcpseat.ReadSmartPass(v, me, moves)
	if !now.Window {
		return autopassWindow{}, false
	}
	stripped := stripVerdicts(moves)
	old := mcpseat.ReadSmartPass(v, me, stripped)
	win := autopassWindow{
		kind:    windowKind(v, me),
		stop:    !now.Pass,
		oldStop: !old.Pass,
		matched: now.Matched,
		heldOld: old.Respond,
		threat:  threatened(v, me),
	}
	win.ownMain = win.kind == "own precombat_main" || win.kind == "own postcombat_main"
	if taken >= 0 && taken < len(moves) {
		m := moves[taken]
		if m.Kind != legal.KindPass && mcpseat.IsResponse(v, me, stripped[taken]) {
			win.acted = true
			win.took = moveName(v, m)
		}
	}
	if win.stop && !win.ownMain {
		for i, m := range moves {
			if mcpseat.IsResponse(v, me, m) {
				win.holders = append(win.holders, moveName(v, moves[i]))
			}
		}
	}
	return win, true
}

func (r *AutopassReport) record(w autopassWindow) {
	t := r.ByKind[w.kind]
	t.Windows++
	if w.stop {
		t.Stops++
	} else {
		t.Passes++
	}
	if w.oldStop {
		t.OldStops++
	}
	if w.oldStop && !w.stop {
		t.QuietHolds++
		if w.acted {
			t.RemovedActed++
			r.RemovedCards[w.took]++
		}
	}
	if w.stop && !w.oldStop {
		t.AddedStops++
		if w.acted {
			t.AddedActed++
		}
	}
	if w.acted {
		t.Acted++
	}
	switch {
	case w.stop && !w.acted && !w.ownMain:
		t.FalseStops++
		if w.matched {
			t.FalseStopsMatched++
		}
		for _, h := range dedupe(w.holders) {
			r.FalseStopCards[h]++
		}
	case !w.stop && w.acted:
		t.Missed++
		r.MissedCards[w.took]++
	}
	if !w.stop && !w.acted && w.threat && w.heldOld {
		t.ThreatMisses++
		r.ThreatCards[w.kind]++
	}
	r.ByKind[w.kind] = t
	var total AutopassTally
	for _, k := range r.ByKind {
		total.add(k)
	}
	r.Total = total
}

// stripVerdicts is the move list as a server before the amendment would
// have sent it: no answers_now.
func stripVerdicts(moves []legal.Move) []legal.Move {
	out := make([]legal.Move, len(moves))
	copy(out, moves)
	for i := range out {
		out[i].AnswersNow = nil
	}
	return out
}

// windowKind: "stack: own", "stack: opponent's spell|ability" by the top
// item, or "<own|opp> <step>" with the stack empty.
func windowKind(v *protocol.GameView, me string) AutopassKind {
	if n := len(v.StackItems); n > 0 {
		mine := true
		for _, it := range v.StackItems {
			if it.Controller != me {
				mine = false
			}
		}
		if mine {
			return "stack: own items"
		}
		top := v.StackItems[n-1]
		what := "ability"
		if top.Kind == "spell" {
			what = "spell"
		}
		if top.Controller == me {
			return "stack: own " + what + " over an opponent's"
		}
		return "stack: opponent's " + what
	}
	whose := "opp"
	for _, s := range v.Seats {
		if s.ID == me && s.Seat == v.Turn.ActiveSeat {
			whose = "own"
		}
	}
	return whose + " " + v.Turn.Step
}

// threatened is the threat lens: an opponent's stack item targets `me` or
// a permanent `me` controls, or, in the declare attackers or declare
// blockers step (where an answer can still change the fight), a creature
// attacks `me` (or what `me` defends), or `me` is attacking. It is coarser
// than the server's match on purpose: it reads no declared answer.
func threatened(v *protocol.GameView, me string) bool {
	fight := v.Turn.Step == "declare_attackers" || v.Turn.Step == "declare_blockers"
	mine := map[string]bool{}
	for _, c := range v.Battlefield.Cards {
		if c.Controller == me {
			mine[c.InstanceID] = true
		}
		if c.AttackingTarget == "" || !fight {
			continue
		}
		if c.Controller == me || c.DefendingPlayer == me || c.AttackingTarget == me {
			return true
		}
	}
	for _, it := range v.StackItems {
		if it.Controller == me {
			continue
		}
		for _, t := range it.Targets {
			if t.ID == me || mine[t.ID] {
				return true
			}
		}
	}
	return false
}

// moveName is a move's card name and its verdict, for the card lists.
func moveName(v *protocol.GameView, m legal.Move) string {
	name := sourceName(v, m.Source.String())
	if name == "" {
		name = m.Label
	}
	verdict := "none"
	if m.AnswersNow != nil {
		verdict = fmt.Sprint(*m.AnswersNow)
	}
	return fmt.Sprintf("%s: %s (answers_now %s)", name, m.Kind, verdict)
}

func sourceName(v *protocol.GameView, id string) string {
	zones := []protocol.ZoneView{v.Battlefield, v.Stack, v.Exile}
	for _, s := range v.Seats {
		zones = append(zones, s.Hand, s.Graveyard, s.Command)
	}
	for _, z := range zones {
		for _, c := range z.Cards {
			if c.InstanceID == id {
				return c.Name
			}
		}
	}
	return ""
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := in[:0:0]
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func addCounts(dst, src map[string]int) map[string]int {
	if dst == nil {
		dst = map[string]int{}
	}
	for k, v := range src {
		dst[k] += v
	}
	return dst
}

func share(n, d int) string {
	if d == 0 {
		return "–"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(n)/float64(d))
}

// Markdown renders the measurement: the totals, then one row per window
// kind, then the cards behind the false stops and the misses.
func (r *AutopassReport) Markdown() string {
	if r == nil || r.Total.Windows == 0 {
		return ""
	}
	var b strings.Builder
	t := r.Total
	nonMain := t
	for k, v := range r.ByKind {
		if k == "own precombat_main" || k == "own postcombat_main" {
			nonMain.Windows -= v.Windows
			nonMain.Stops -= v.Stops
			nonMain.Passes -= v.Passes
		}
	}
	fmt.Fprintf(&b, "### Smart auto-pass (#4734 slice 8)\n\n")
	fmt.Fprintf(&b, "%d games, %d priority windows (%.1f per game, %.1f per seat-game). ",
		r.Games, t.Windows, float64(t.Windows)/float64(max(r.Games, 1)), float64(t.Windows)/float64(max(r.SeatGames, 1)))
	fmt.Fprintf(&b, "Auto-passed %d (%s), stopped %d (%s); before the amendment it would have stopped %d (%s).\n\n",
		t.Passes, share(t.Passes, t.Windows), t.Stops, share(t.Stops, t.Windows), t.OldStops, share(t.OldStops, t.Windows))
	fmt.Fprintf(&b, "Outside the seat's own main phases: %d windows, %d stops; false stops %d (%s of those stops, %d held by a matched answer), missed answers %d (%s of %d auto-passes), threat-lens possible misses %d.\n\n",
		nonMain.Windows, nonMain.Stops, t.FalseStops, share(t.FalseStops, nonMain.Stops), t.FalseStopsMatched,
		t.Missed, share(t.Missed, nonMain.Passes), nonMain.Passes, t.ThreatMisses)
	fmt.Fprintf(&b, "The amendment took away %d stops (the bot responded in %d of them: ADR 0009's acceptance bar is zero) and added %d (the bot responded in %d).\n\n",
		t.QuietHolds, t.RemovedActed, t.AddedStops, t.AddedActed)
	b.WriteString("| Window | Windows | Auto-passed | Stopped | Stopped before | False stops (matched) | Bot responded | Missed | Removed, bot responded | Threat misses |\n")
	b.WriteString("|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	kinds := make([]string, 0, len(r.ByKind))
	for k := range r.ByKind {
		kinds = append(kinds, k)
	}
	sort.Slice(kinds, func(i, j int) bool {
		a, c := r.ByKind[kinds[i]], r.ByKind[kinds[j]]
		if a.Windows != c.Windows {
			return a.Windows > c.Windows
		}
		return kinds[i] < kinds[j]
	})
	for _, k := range kinds {
		v := r.ByKind[k]
		fmt.Fprintf(&b, "| %s | %d | %d (%s) | %d (%s) | %d | %d (%d) | %d | %d | %d | %d |\n",
			k, v.Windows, v.Passes, share(v.Passes, v.Windows), v.Stops, share(v.Stops, v.Windows),
			v.OldStops, v.FalseStops, v.FalseStopsMatched, v.Acted, v.Missed, v.RemovedActed, v.ThreatMisses)
	}
	writeCounts(&b, "Moves holding a false stop", r.FalseStopCards)
	writeCounts(&b, "Moves the bot took in a missed window", r.MissedCards)
	writeCounts(&b, "Moves the bot took in a stop the amendment removed", r.RemovedCards)
	writeCounts(&b, "Threat-lens possible misses by window", r.ThreatCards)
	return b.String()
}

func writeCounts(b *strings.Builder, title string, m map[string]int) {
	if len(m) == 0 {
		return
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if m[keys[i]] != m[keys[j]] {
			return m[keys[i]] > m[keys[j]]
		}
		return keys[i] < keys[j]
	})
	fmt.Fprintf(b, "\n%s:\n\n", title)
	for i, k := range keys {
		if i == 15 {
			fmt.Fprintf(b, "- … and %d more\n", len(keys)-i)
			break
		}
		fmt.Fprintf(b, "- %s: %d\n", k, m[k])
	}
}
