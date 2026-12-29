package suite

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/decisionlog"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/model"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// harvest.go pulls candidate windows out of decision logs into an
// inbox of UNLABELLED positions.
//
// It exists because labelling is the expensive half of a position
// suite and finding the windows worth labelling is the cheap half. A
// game writes thousands of windows, almost all of them a forced pass;
// the ones worth a human's attention are the escalated ones, the ones
// where the two layers disagreed, and the ones where something in the
// funnel failed. Those filters are this file.
//
// Nothing here writes an `expected`. A harvested position is a
// question, and Run skips it until somebody answers it.

// HarvestFilter narrows the windows worth looking at. The zero value
// takes every record that carries a full Input.
type HarvestFilter struct {
	// Escalated keeps only windows that left Layer A — the ones a
	// model tier is actually judged on.
	Escalated bool
	// Disagree keeps only windows where the model's parsed index and
	// the heuristic's differ and both are valid. These are the
	// highest-value labelling candidates: one of the two layers is
	// wrong and a human can say which.
	Disagree bool
	// Fallbacks keeps windows whose funnel fallback (Trace.Fallback)
	// or runner fallback is one of these — "malformed",
	// "out-of-range", "timeout", "no-budget", "error".
	Fallbacks []string
	// Layers keeps windows answered by one of these layers ("A",
	// "B", "C", "random").
	Layers []string
	// Seats keeps windows for these seat indices.
	Seats []int
	// Tags keeps windows whose auto-tags include one of these.
	Tags []string
	// Limit caps how many positions are written. Zero is no cap.
	Limit int
	// Seed makes the sampling deterministic when Limit cuts: the
	// same logs and the same seed select the same windows, which is
	// what makes a harvested corpus reviewable. Re-running that
	// harvest into the inbox it already filled is a no-op — a
	// position whose file is already there, byte for byte, is
	// counted as Unchanged rather than written again under a new
	// id.
	Seed int64
}

// HarvestReport is what one harvest did.
type HarvestReport struct {
	// Files is the logs that were read.
	Files []string `json:"files"`
	// Records is every line scanned; Full is how many carried an
	// Input (a compact record cannot become a position).
	Records int `json:"records"`
	Full    int `json:"full"`
	// Candidates is how many passed the filter, before Limit.
	Candidates int `json:"candidates"`
	// Written is how many position files were created, and Paths
	// names them.
	Written int      `json:"written"`
	Paths   []string `json:"paths,omitempty"`
	// Unchanged is how many candidates were already in the inbox,
	// byte for byte, and so were not written again. A repeat of the
	// same harvest reports every candidate here and writes nothing.
	Unchanged int `json:"unchanged,omitempty"`
}

// Harvest reads the named decision logs and writes one unlabelled
// position per window that passes the filter.
func Harvest(paths []string, filter HarvestFilter, outDir string) (HarvestReport, error) {
	rep := HarvestReport{Files: paths}
	var candidates []Position

	for _, path := range paths {
		// Each seat's told decklist (#9968) comes before that seat's
		// first window, so a window's position is given the list as it
		// is read. A log written before the record existed has none.
		decks := map[string][]aiseat.DeckCard{}
		err := decisionlog.ScanAll(path, func(rec decisionlog.Record) error {
			if rec.Kind == decisionlog.KindOwnDeck {
				decks[rec.Game+"/"+rec.Seat] = rec.OwnDeck
				return nil
			}
			if rec.Kind != "" {
				return nil
			}
			rep.Records++
			if rec.Input == nil || len(rec.Input.Moves) == 0 {
				// A compact record (escalated mode's forced passes)
				// has the move list but no view; a position without a
				// view cannot be rendered, replayed or labelled.
				return nil
			}
			rep.Full++
			if !keep(rec, filter) {
				return nil
			}
			pos := positionFrom(rec, path)
			pos.OwnDeck = decks[rec.Game+"/"+rec.Seat]
			candidates = append(candidates, pos)
			return nil
		})
		if err != nil {
			return rep, fmt.Errorf("suite: harvest %s: %w", path, err)
		}
	}
	rep.Candidates = len(candidates)
	candidates = sample(candidates, filter.Limit, filter.Seed)

	if err := os.MkdirAll(outDir, 0o700); err != nil {
		return rep, fmt.Errorf("suite: create %s: %w", outDir, err)
	}
	used := map[string]bool{}
	for _, p := range candidates {
		id, already, err := placeID(p, used, outDir)
		if err != nil {
			return rep, err
		}
		used[id] = true
		if already {
			rep.Unchanged++
			continue
		}
		p.ID = id
		written, err := p.Write(outDir)
		if err != nil {
			return rep, err
		}
		rep.Written++
		rep.Paths = append(rep.Paths, written)
	}
	return rep, nil
}

// keep applies the filter to one record.
func keep(rec decisionlog.Record, f HarvestFilter) bool {
	if f.Escalated && !rec.Escalated() {
		return false
	}
	if f.Disagree && !disagreed(rec) {
		return false
	}
	if len(f.Fallbacks) > 0 && !matchesFallback(rec, f.Fallbacks) {
		return false
	}
	if len(f.Layers) > 0 && !matchesAny(f.Layers, rec.Trace.Layer) {
		return false
	}
	if len(f.Seats) > 0 {
		found := false
		for _, s := range f.Seats {
			if s == rec.SeatIndex {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	if len(f.Tags) > 0 {
		tags := autoTags(rec)
		found := false
		for _, want := range f.Tags {
			for _, got := range tags {
				if strings.EqualFold(strings.TrimSpace(want), got) {
					found = true
				}
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func matchesFallback(rec decisionlog.Record, want []string) bool {
	if matchesAny(want, rec.Trace.Fallback, rec.Final.RunnerFallback) {
		return true
	}
	return rec.Trace.TimedOut && matchesAny(want, aiseat.FallbackTimeout)
}

// disagreed reports whether the model and the heuristic wanted
// different moves, both of them valid.
//
// It reads the model's own pick rather than the final index on
// purpose: a model answer that was parsed and then discarded (out of
// range, or overruled) is still what the model wanted, and a window
// where the two layers pulled apart is worth labelling whichever one
// won. The pick is ModelIndex when the record has one (#2196) — the
// move the reply resolved to once its label was checked — and
// ParsedIndex otherwise.
func disagreed(rec decisionlog.Record) bool {
	mi := modelPick(rec.Trace)
	if mi == nil || rec.Input == nil {
		return false
	}
	m, h, n := *mi, rec.Trace.HeuristicIndex, len(rec.Input.Moves)
	if m < 0 || m >= n || h < 0 || h >= n {
		return false
	}
	return m != h
}

func matchesAny(want []string, got ...string) bool {
	for _, w := range want {
		w = strings.TrimSpace(w)
		if w == "" {
			continue
		}
		for _, g := range got {
			if g != "" && strings.EqualFold(w, g) {
				return true
			}
		}
	}
	return false
}

// autoTags guesses a position's tags from the shape of the window.
// They are a starting point for the labeller, not a claim: a harvest
// knows what kinds of move were on offer and nothing about why the
// window is interesting.
func autoTags(rec decisionlog.Record) []string {
	if rec.Input == nil {
		return nil
	}
	seen := map[string]bool{}
	for _, mv := range rec.Input.Moves {
		switch mv.Kind {
		case legal.KindBlock:
			seen["block"] = true
		case legal.KindAttack:
			seen["attack"] = true
		case legal.KindChoice:
			seen["choice"] = true
		case legal.KindLand:
			seen["land"] = true
		case legal.KindMulligan:
			seen["mulligan"] = true
		case legal.KindCast:
			seen["cast"] = true
		case legal.KindSpecialAction:
			seen["special_action"] = true
		case legal.KindPass, legal.KindActivate, legal.KindMana:
			// Present in almost every window; tagging on them would
			// make the tag mean nothing.
		}
	}
	if len(rec.Input.View.StackItems) > 0 {
		seen["stack-response"] = true
	}
	out := make([]string, 0, len(seen))
	for t := range seen {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// positionFrom projects a record into an unlabelled position.
func positionFrom(rec decisionlog.Record, logPath string) Position {
	in := *rec.Input
	p := Position{
		ID:   harvestID(rec),
		V:    PositionVersion,
		Tags: autoTags(rec),
		Source: Source{
			GameID: rec.Game,
			Seat:   rec.SeatIndex,
			Seq:    rec.Seq,
			Turn:   rec.Turn,
			Step:   rec.Step,
			Log:    logPath,
		},
		Input:     in,
		Expected:  Expected{Accept: []Matcher{}},
		AtCapture: captureOf(rec),
	}
	return p
}

// captureOf records what the funnel picked when this window was
// played, so a labeller can see whether they are agreeing with the
// machine or overruling it.
func captureOf(rec decisionlog.Record) AtCapture {
	var ac AtCapture
	n := len(rec.Input.Moves)
	if h := rec.Trace.HeuristicIndex; h >= 0 && h < n {
		ac.Heuristic = &Pick{Index: h, Label: rec.Input.Moves[h].Label}
	}
	if mi := modelPick(rec.Trace); rec.Trace.Layer == model.LayerC && mi != nil {
		m := *mi
		pick := &ModelPick{Index: m, ID: rec.Trace.Model, Layer: rec.Trace.Layer}
		if m >= 0 && m < n {
			pick.Label = rec.Input.Moves[m].Label
		}
		ac.Model = pick
	}
	return ac
}

// modelPick is the move a model reply resolved to: ModelIndex, which
// a record written since #2196 carries, else the number it wrote.
func modelPick(tr aiseat.Trace) *int {
	if tr.ModelIndex != nil {
		return tr.ModelIndex
	}
	return tr.ParsedIndex
}

// harvestID is <game[:8]>-s<seat>-seq<seq>: short enough to type,
// long enough to find the window again in the log it came from.
func harvestID(rec decisionlog.Record) string {
	game := rec.Game
	if len(game) > 8 {
		game = game[:8]
	}
	if game == "" {
		game = "unknown"
	}
	return fmt.Sprintf("%s-s%d-seq%d", game, rec.SeatIndex, rec.Seq)
}

// placeID picks the id this position is written under and reports
// whether it is already in the inbox unchanged.
//
// Two things collide here and they want opposite answers. Within one
// harvest the id scheme admits genuine duplicates — a window that
// committed nothing has seq 0, and a seat can have several in a row —
// and those are different positions that both deserve a file, so they
// get a -2, -3 suffix. Across harvests the same window harvested
// twice is the SAME position, and writing it again under a new id
// would quietly double the corpus every time someone re-ran the
// command.
//
// So an existing file is compared byte for byte against what would be
// written: identical means the candidate is already there and is
// skipped; different under the same id means a real collision with
// something else, and the suffix search continues.
func placeID(p Position, used map[string]bool, outDir string) (string, bool, error) {
	for n := 1; ; n++ {
		cand := p.ID
		if n > 1 {
			cand = fmt.Sprintf("%s-%d", p.ID, n)
		}
		if used[cand] {
			continue
		}
		q := p
		q.ID = cand
		blob, err := q.Marshal()
		if err != nil {
			return "", false, err
		}
		path := filepath.Join(outDir, cand+".json")
		onDisk, err := os.ReadFile(path)
		switch {
		case errors.Is(err, os.ErrNotExist):
			return cand, false, nil
		case err != nil:
			return "", false, fmt.Errorf("suite: read %s: %w", path, err)
		case bytes.Equal(bytes.TrimSpace(onDisk), bytes.TrimSpace(blob)):
			return cand, true, nil
		}
	}
}

// sample cuts the candidate list to limit, deterministically.
//
// Deterministic because a corpus that changes shape every time it is
// harvested cannot be reviewed: the same logs and the same seed have
// to produce the same inbox, or the reviewer is chasing a moving
// target. The order of what survives is the log's own, so the inbox
// still reads chronologically.
func sample(in []Position, limit int, seed int64) []Position {
	if limit <= 0 || len(in) <= limit {
		return in
	}
	idx := make([]int, len(in))
	for i := range idx {
		idx[i] = i
	}
	rng := rand.New(rand.NewPCG(uint64(seed), 0x5EED))
	rng.Shuffle(len(idx), func(i, j int) { idx[i], idx[j] = idx[j], idx[i] })
	idx = idx[:limit]
	sort.Ints(idx)
	out := make([]Position, 0, limit)
	for _, i := range idx {
		out = append(out, in[i])
	}
	return out
}
