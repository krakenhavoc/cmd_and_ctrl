package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/decisionlog"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// countingPolicy remembers how many windows it has decided, as the
// heuristic remembers its library clock: its answer depends on its
// history, not only on the window.
type countingPolicy struct{ seen int }

func (p *countingPolicy) Name() string { return "counting" }

func (p *countingPolicy) Decide(_ context.Context, in aiseat.Input) (aiseat.Decision, error) {
	p.seen++
	return aiseat.Decision{Index: p.seen % len(in.Moves), Reason: "seen"}, nil
}

func (p *countingPolicy) Rank(_ context.Context, in aiseat.Input) []heuristic.Candidate {
	return []heuristic.Candidate{{Index: 0, Value: float64(p.seen), Reason: "seen so far"}}
}

func redecideLog(t *testing.T, recs ...decisionlog.Record) string {
	t.Helper()
	var buf bytes.Buffer
	for _, r := range recs {
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		buf.Write(b)
		buf.WriteByte('\n')
	}
	path := filepath.Join(t.TempDir(), "g.decisions.jsonl")
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func redecideRecord(seq uint64, seat, logged int, withInput bool) decisionlog.Record {
	r := decisionlog.Record{V: decisionlog.RecordVersion, Seq: seq, SeatIndex: seat, Turn: 3, Step: "precombat_main",
		Decision: decisionlog.Decision{Index: logged}}
	if withInput {
		r.Input = &aiseat.Input{Moves: []legal.Move{{Kind: legal.KindPass, Label: "Pass priority"}, {Kind: legal.KindCast, Label: "Cast it"}}}
	}
	return r
}

func TestRedecideReplaysTheSeatsHistoryFirst(t *testing.T) {
	path := redecideLog(t,
		redecideRecord(1, 0, 1, true),  // fed: the policy's 1st window, answers 1
		redecideRecord(2, 1, 0, true),  // another seat's: not fed
		redecideRecord(3, 0, 0, false), // Layer A, no Input: the heuristic never saw it
		redecideRecord(4, 0, 1, true),  // fed: the 2nd, answers 0, logged 1: a divergence
		redecideRecord(5, 0, 1, true),  // fed: the 3rd, answers 1
		redecideRecord(6, 0, 0, true),  // the window asked about
		redecideRecord(7, 0, 0, true),  // after it: not fed
	)
	res, err := redecideWindow(path, 6, -1, func() redecider { return &countingPolicy{} })
	if err != nil {
		t.Fatal(err)
	}
	if res.Seat != 0 || res.Fed != 3 {
		t.Fatalf("seat %d fed %d; want seat 0 fed 3", res.Seat, res.Fed)
	}
	// The ranking and the decision both see the three fed windows: a
	// fresh policy would rank at 0 and decide index 1.
	if len(res.Ranked) != 1 || res.Ranked[0].Value != 3 {
		t.Errorf("ranked %+v; want one candidate valued 3 (three windows fed first)", res.Ranked)
	}
	if res.Decision.Index != 0 {
		t.Errorf("decision %d; want 0 (the 4th window this policy decided)", res.Decision.Index)
	}
	if len(res.Diverged) != 1 || res.Diverged[0].Seq != 4 || res.Diverged[0].Logged != 1 || res.Diverged[0].Replay != 0 {
		t.Errorf("diverged %+v; want only seq 4, logged 1, replayed 0", res.Diverged)
	}

	out := redecideReport(res, 0)
	for _, want := range []string{"fed 3 earlier windows of seat 0; 1 decided differently", "seq 4", "warning:", "replay:  0 Pass priority"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestRedecideRefusesAWindowItCannotReplay(t *testing.T) {
	path := redecideLog(t,
		redecideRecord(1, 0, 0, true),
		redecideRecord(2, 0, 0, false),
		redecideRecord(3, 1, 0, true),
	)
	newPolicy := func() redecider { return &countingPolicy{} }
	for _, c := range []struct {
		seq  uint64
		seat int
		want string
	}{
		{2, -1, "has no Input"},
		{9, -1, "no window with seq 9"},
		{3, 0, "seat 1's, not seat 0's"},
	} {
		if _, err := redecideWindow(path, c.seq, c.seat, newPolicy); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("seq %d seat %d: err %v; want one containing %q", c.seq, c.seat, err, c.want)
		}
	}
}
