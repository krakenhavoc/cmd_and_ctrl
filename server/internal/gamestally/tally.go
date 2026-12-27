// Package gamestally is the bot games-played tally (#8662): every
// `boteval arena` and `boteval strength` run that plays a game records
// one line of what it played, and `boteval tally` sums them.
//
// The tally is a directory, docs/bot-measurements/games-tally/, with one
// small CSV file per run under a name no other run can take. Two
// branches that both ran games each add their own file, so git merges
// them without a conflict, which one shared file appended to by every
// lane could never do. The sum is read off the directory, never stored
// beside it except as the dated total in games-tally.md.
package gamestally

import (
	"crypto/rand"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Header is the first row of every tally file, in this order.
var Header = []string{"date", "tool", "rev", "table", "seats", "games", "estimate", "note"}

// EnvSwitch turns the automatic append off when it is "off", "0",
// "false" or "no" (any case), as --no-tally does for one run.
const EnvSwitch = "CMDCTRL_GAMES_TALLY"

// RelDir is the tally directory relative to the repository root.
const RelDir = "docs/bot-measurements/games-tally"

// Entry is one line: a run's games at one kind of table.
type Entry struct {
	// Date is when the run finished, written in UTC to the second.
	Date time.Time
	// Tool is what played them: arena, arena-pressure, strength, or
	// backfill for the estimate read off the older write-ups.
	Tool string
	// Rev is the branch and commit the run was built from,
	// "branch@sha", or "unknown".
	Rev string
	// Table is the table kind: commander, two-headed-giant, emperor,
	// archenemy, planechase, a format, or strength's --tables value.
	Table string
	// Seats is the seats at each table; 0 when the line mixes sizes.
	Seats int
	// Games is how many games were played to an end, a stall or the
	// turn budget.
	Games int
	// Estimate marks a count that was not measured as it was played.
	Estimate bool
	// Note is free text: the contestants, or how an estimate was made.
	Note string
}

func (e Entry) row() []string {
	est := "0"
	if e.Estimate {
		est = "1"
	}
	return []string{
		e.Date.UTC().Truncate(time.Second).Format(time.RFC3339),
		e.Tool,
		e.Rev,
		e.Table,
		strconv.Itoa(e.Seats),
		strconv.Itoa(e.Games),
		est,
		e.Note,
	}
}

// Disabled reports whether the environment switch turns appends off.
func Disabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(EnvSwitch))) {
	case "off", "0", "false", "no":
		return true
	}
	return false
}

// FindDir walks up from start to the directory holding
// docs/bot-measurements and returns that root's tally directory. It
// returns "" when no ancestor holds one: a boteval run outside the
// repository records nothing.
func FindDir(start string) string {
	dir, err := filepath.Abs(start)
	if err != nil {
		return ""
	}
	for {
		if fi, err := os.Stat(filepath.Join(dir, "docs", "bot-measurements")); err == nil && fi.IsDir() {
			return filepath.Join(dir, filepath.FromSlash(RelDir))
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// Append writes entries to a new file in dir, named by the first
// entry's date and tool and a random suffix, and returns its path. The
// file is created exclusively: an existing name is never overwritten.
func Append(dir string, entries ...Entry) (string, error) {
	if len(entries) == 0 {
		return "", errors.New("games tally: nothing to append")
	}
	for _, e := range entries {
		if e.Games < 0 || e.Seats < 0 {
			return "", fmt.Errorf("games tally: negative count in %+v", e)
		}
		if e.Tool == "" || strings.ContainsAny(e.Tool, `/\ `) {
			return "", fmt.Errorf("games tally: tool %q must be one word", e.Tool)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("games tally: %w", err)
	}
	first := entries[0]
	for attempt := 0; ; attempt++ {
		var b [4]byte
		if _, err := rand.Read(b[:]); err != nil {
			return "", fmt.Errorf("games tally: %w", err)
		}
		name := fmt.Sprintf("%s-%s-%s.csv", first.Date.UTC().Format("20060102T150405Z"), first.Tool, hex.EncodeToString(b[:]))
		path := filepath.Join(dir, name)
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) && attempt < 8 {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("games tally: %w", err)
		}
		w := csv.NewWriter(f)
		_ = w.Write(Header)
		for _, e := range entries {
			_ = w.Write(e.row())
		}
		w.Flush()
		if err := w.Error(); err != nil {
			_ = f.Close()
			return "", fmt.Errorf("games tally: %w", err)
		}
		return path, f.Close()
	}
}

// Record is the automatic append a boteval run makes: it resolves the
// directory (dir, or the one above the working directory when dir is
// ""), honours the skip switches, and drops lines with no games. It
// returns the file written, or "" and the reason it wrote none. A go
// test never records into the repository unless it names its dir.
func Record(dir string, skip bool, entries ...Entry) (path, why string, err error) {
	if skip {
		return "", "skipped (--no-tally)", nil
	}
	if Disabled() {
		return "", "skipped (" + EnvSwitch + ")", nil
	}
	kept := entries[:0:0]
	for _, e := range entries {
		if e.Games > 0 {
			kept = append(kept, e)
		}
	}
	if len(kept) == 0 {
		return "", "no games played", nil
	}
	if dir == "" {
		if testing.Testing() {
			return "", "skipped (a test names its own dir)", nil
		}
		wd, werr := os.Getwd()
		if werr != nil {
			return "", "", werr
		}
		if dir = FindDir(wd); dir == "" {
			return "", "no docs/bot-measurements above " + wd, nil
		}
	}
	path, err = Append(dir, kept...)
	return path, "", err
}

// Read parses every *.csv file in dir, in name order. A missing dir is
// an empty tally. A file with a wrong header or a malformed row is an
// error naming it.
func Read(dir string) ([]Entry, error) {
	names, err := filepath.Glob(filepath.Join(dir, "*.csv"))
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	var out []Entry
	for _, name := range names {
		got, err := readFile(name)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(name), err)
		}
		out = append(out, got...)
	}
	return out, nil
}

func readFile(path string) ([]Entry, error) {
	f, err := os.Open(path) // #nosec G304 -- a file in the tally dir
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	r := csv.NewReader(f)
	r.FieldsPerRecord = len(Header)
	head, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("header: %w", err)
	}
	if strings.Join(head, ",") != strings.Join(Header, ",") {
		return nil, fmt.Errorf("header is %q, want %q", strings.Join(head, ","), strings.Join(Header, ","))
	}
	var out []Entry
	for line := 2; ; line++ {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		e, err := parseRow(rec)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		out = append(out, e)
	}
}

func parseRow(rec []string) (Entry, error) {
	d, err := time.Parse(time.RFC3339, rec[0])
	if err != nil {
		// A line written by hand may give the day alone.
		if d, err = time.Parse("2006-01-02", rec[0]); err != nil {
			return Entry{}, fmt.Errorf("date %q is neither RFC 3339 nor YYYY-MM-DD", rec[0])
		}
	}
	d = d.UTC()
	seats, err := strconv.Atoi(rec[4])
	if err != nil || seats < 0 {
		return Entry{}, fmt.Errorf("seats %q is not a count", rec[4])
	}
	games, err := strconv.Atoi(rec[5])
	if err != nil || games < 0 {
		return Entry{}, fmt.Errorf("games %q is not a count", rec[5])
	}
	var est bool
	switch rec[6] {
	case "0":
	case "1":
		est = true
	default:
		return Entry{}, fmt.Errorf("estimate %q is not 0 or 1", rec[6])
	}
	if rec[1] == "" {
		return Entry{}, errors.New("tool is empty")
	}
	return Entry{Date: d, Tool: rec[1], Rev: rec[2], Table: rec[3], Seats: seats, Games: games, Estimate: est, Note: rec[7]}, nil
}

// Totals is the tally summed.
type Totals struct {
	Games     int            `json:"games"`
	Measured  int            `json:"measured"`
	Estimated int            `json:"estimated"`
	Runs      int            `json:"runs"`
	ByTool    map[string]int `json:"by_tool"`
	First     time.Time      `json:"first"`
	Last      time.Time      `json:"last"`
}

// Sum adds the entries up. Runs counts measured lines; the backfill is
// one line, not a run.
func Sum(entries []Entry) Totals {
	t := Totals{ByTool: map[string]int{}}
	for _, e := range entries {
		t.Games += e.Games
		t.ByTool[e.Tool] += e.Games
		if e.Estimate {
			t.Estimated += e.Games
		} else {
			t.Measured += e.Games
			t.Runs++
		}
		if t.First.IsZero() || e.Date.Before(t.First) {
			t.First = e.Date
		}
		if e.Date.After(t.Last) {
			t.Last = e.Date
		}
	}
	return t
}

// Tools returns ByTool's keys, most games first, then by name.
func (t Totals) Tools() []string {
	out := make([]string, 0, len(t.ByTool))
	for k := range t.ByTool {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool {
		if t.ByTool[out[i]] != t.ByTool[out[j]] {
			return t.ByTool[out[i]] > t.ByTool[out[j]]
		}
		return out[i] < out[j]
	})
	return out
}

// Text is the plain report `boteval tally` prints.
func (t Totals) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "games played: %s (%s measured in %d runs, %s estimated)\n",
		Thousands(t.Games), Thousands(t.Measured), t.Runs, Thousands(t.Estimated))
	for _, k := range t.Tools() {
		fmt.Fprintf(&b, "  %-16s %s\n", k, Thousands(t.ByTool[k]))
	}
	return b.String()
}

// Thousands prints n with comma separators.
func Thousands(n int) string {
	s := strconv.Itoa(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if neg {
		return "-" + s
	}
	return s
}

// The markers around the generated total in games-tally.md.
const (
	MarkBegin = "<!-- games-tally:begin (boteval tally --md rewrites this block) -->"
	MarkEnd   = "<!-- games-tally:end -->"
)

// RewriteMarkdown replaces the block between MarkBegin and MarkEnd in
// md with t's total as of asOf.
func RewriteMarkdown(md string, t Totals, asOf time.Time) (string, error) {
	i := strings.Index(md, MarkBegin)
	j := strings.Index(md, MarkEnd)
	if i < 0 || j < i {
		return "", errors.New("games tally: the markdown has no begin/end markers")
	}
	var b strings.Builder
	b.WriteString(MarkBegin)
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "**%s games** as of %s: %s measured in %d runs, and an estimated %s from the write-ups made before the tally existed.\n\n",
		Thousands(t.Games), asOf.UTC().Format("2006-01-02"), Thousands(t.Measured), t.Runs, Thousands(t.Estimated))
	b.WriteString("| tool | games |\n|---|---:|\n")
	for _, k := range t.Tools() {
		fmt.Fprintf(&b, "| %s | %s |\n", k, Thousands(t.ByTool[k]))
	}
	b.WriteString("\n")
	return md[:i] + b.String() + md[j:], nil
}
