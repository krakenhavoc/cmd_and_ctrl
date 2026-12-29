package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/decisionlog"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// redecide.go is `boteval redecide` (#10096): one logged window of a
// heuristic seat, decided again with the seat's history.
//
// The heuristic is not a pure function of its Input. It carries memory
// from window to window: the library clock's marks (#6790), the turn's
// holds, the plan's tail and more. A window re-decided with a fresh
// heuristic.New() has none of that, and it can name another move: data163
// found a pass on seed 16303013 that a fresh policy turns into a cast of
// Shamanic Revelation (+3.60), because the fresh policy has no library
// clock.
//
// A seat's own log holds everything its heuristic saw. Layer A windows
// never reach the heuristic, and the escalated and all modes keep the
// Input of every window that does. So the subcommand feeds the seat's
// logged windows before the asked one, in order, through one policy, and
// then asks it about that window. Every fed window whose answer differs
// from the logged one is reported: the history is then not the game's,
// and the answer below it is not to be trusted either.
//
// Rank and Decide each get their own replay. Both read the policy's
// memory and Decide also writes it, so asking one after the other on one
// policy would show the second a state the game never had.

// redecider is the part of the heuristic policy a replay needs.
type redecider interface {
	aiseat.Policy
	Rank(ctx context.Context, in aiseat.Input) []heuristic.Candidate
}

// redecideDivergence is one fed window whose decision differs from the
// logged one.
type redecideDivergence struct {
	Seq            uint64
	Turn           int
	Step           string
	Logged, Replay int
	LoggedReason   string
	ReplayReason   string
}

// redecideResult is one replayed window.
type redecideResult struct {
	Seat     int
	Fed      int
	Diverged []redecideDivergence
	Target   decisionlog.Record
	Ranked   []heuristic.Candidate
	Decision aiseat.Decision
}

var errRedecideDone = errors.New("redecide: target reached")

func runRedecide(args []string) int {
	fs := flag.NewFlagSet("redecide", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	logPath := fs.String("log", "", "a game's decision log (<game>.decisions.jsonl[.gz]) written with --decision-log-mode escalated or all")
	seq := fs.Uint64("seq", 0, "the window to re-decide: its seq in the log")
	seat := fs.Int("seat", -1, "the seat whose history is replayed (default: the window's own seat)")
	top := fs.Int("top", 15, "how many ranked moves to print; 0 prints them all")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *logPath == "" || *seq == 0 {
		fmt.Fprintln(os.Stderr, "boteval redecide: --log and --seq are required")
		return 2
	}
	res, err := redecideWindow(*logPath, *seq, *seat, func() redecider { return heuristic.New() })
	if err != nil {
		fmt.Fprintf(os.Stderr, "boteval redecide: %v\n", err)
		return 1
	}
	fmt.Print(redecideReport(res, *top))
	return 0
}

// redecideWindow replays seat's logged windows before window seq through
// policies made by newPolicy, then ranks and decides window seq. A seat
// below 0 is window seq's own seat.
func redecideWindow(path string, seq uint64, seat int, newPolicy func() redecider) (redecideResult, error) {
	target, err := findWindow(path, seq)
	if err != nil {
		return redecideResult{}, err
	}
	if seat < 0 {
		seat = target.SeatIndex
	}
	if target.SeatIndex != seat {
		return redecideResult{}, fmt.Errorf("window %d is seat %d's, not seat %d's", seq, target.SeatIndex, seat)
	}
	res := redecideResult{Seat: seat, Target: target}
	ctx := context.Background()

	pol := newPolicy()
	res.Fed, res.Diverged, err = feedHistory(ctx, path, seq, seat, pol, true)
	if err != nil {
		return redecideResult{}, err
	}
	res.Ranked = pol.Rank(ctx, *target.Input)

	pol = newPolicy()
	if _, _, err = feedHistory(ctx, path, seq, seat, pol, false); err != nil {
		return redecideResult{}, err
	}
	if res.Decision, err = pol.Decide(ctx, *target.Input); err != nil {
		return redecideResult{}, fmt.Errorf("window %d: %w", seq, err)
	}
	return res, nil
}

// findWindow is the logged window seq, which must carry its Input.
func findWindow(path string, seq uint64) (decisionlog.Record, error) {
	var found *decisionlog.Record
	err := decisionlog.Scan(path, func(rec decisionlog.Record) error {
		if rec.Seq == seq {
			found = &rec
			return errRedecideDone
		}
		return nil
	})
	if err != nil && !errors.Is(err, errRedecideDone) {
		return decisionlog.Record{}, err
	}
	if found == nil {
		return decisionlog.Record{}, fmt.Errorf("no window with seq %d in %s", seq, path)
	}
	if found.Input == nil || len(found.Input.Moves) == 0 {
		return decisionlog.Record{}, fmt.Errorf("window %d has no Input: Layer A answered it, or the log's mode keeps no board (use --decision-log-mode escalated or all)", seq)
	}
	return *found, nil
}

// feedHistory decides, in log order, every window of seat before seq that
// carries an Input. With compare it returns the windows whose answer
// differs from the logged decision.
func feedHistory(ctx context.Context, path string, seq uint64, seat int, pol aiseat.Policy, compare bool) (int, []redecideDivergence, error) {
	fed := 0
	var diverged []redecideDivergence
	err := decisionlog.Scan(path, func(rec decisionlog.Record) error {
		if rec.Seq >= seq {
			return errRedecideDone
		}
		if rec.SeatIndex != seat || rec.Input == nil || len(rec.Input.Moves) == 0 {
			return nil
		}
		d, err := pol.Decide(ctx, *rec.Input)
		if err != nil {
			return fmt.Errorf("window %d: %w", rec.Seq, err)
		}
		fed++
		if compare && d.Index != rec.Decision.Index {
			diverged = append(diverged, redecideDivergence{
				Seq: rec.Seq, Turn: rec.Turn, Step: rec.Step,
				Logged: rec.Decision.Index, Replay: d.Index,
				LoggedReason: rec.Decision.Reason, ReplayReason: d.Reason,
			})
		}
		return nil
	})
	if err != nil && !errors.Is(err, errRedecideDone) {
		return 0, nil, err
	}
	return fed, diverged, nil
}

// redecideReport is the replay as text: the fed history, the logged and
// replayed decisions, and the ranking, at most top moves of it (0: all).
func redecideReport(res redecideResult, top int) string {
	var b strings.Builder
	pf := func(format string, a ...any) { _, _ = fmt.Fprintf(&b, format, a...) }
	t := res.Target
	moves := t.Input.Moves
	label := func(i int) string {
		if i >= 0 && i < len(moves) {
			return moves[i].Label
		}
		return fmt.Sprintf("(index %d)", i)
	}
	pf("window %d: seat %d, turn %d, %s, %d moves\n", t.Seq, res.Seat, t.Turn, t.Step, len(moves))
	pf("fed %d earlier windows of seat %d; %d decided differently from the log\n", res.Fed, res.Seat, len(res.Diverged))
	for i, d := range res.Diverged {
		if i == 10 {
			pf("  … and %d more\n", len(res.Diverged)-i)
			break
		}
		pf("  seq %d (turn %d, %s): logged %d %q, replay %d %q\n", d.Seq, d.Turn, d.Step, d.Logged, d.LoggedReason, d.Replay, d.ReplayReason)
	}
	if len(res.Diverged) > 0 {
		pf("warning: the replayed history is not the game's, so the answer below may not be either\n")
	}
	pf("\nlogged:  %d %s | %s\n", t.Decision.Index, label(t.Decision.Index), t.Decision.Reason)
	pf("replay:  %d %s | %s\n", res.Decision.Index, label(res.Decision.Index), res.Decision.Reason)
	if res.Ranked == nil {
		pf("\nno ranking: Rank prices no mulligan, opening roll or combat declaration window\n")
		return b.String()
	}
	pf("\nranked:\n")
	for i, c := range res.Ranked {
		if top > 0 && i == top {
			pf("  … and %d more\n", len(res.Ranked)-i)
			break
		}
		pf("  %8.2f  %s | %s\n", c.Value, strings.TrimSpace(label(c.Index)), c.Reason)
	}
	return b.String()
}
