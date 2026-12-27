package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/pinned"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/suite"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/botarena"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/gamestally"
)

// strength.go is `boteval strength` (#3615): the two numbers that say
// whether the heuristic got better.
//
//  1. The strength report: today's heuristic against the heuristic
//     pinned at pinned.Commit, two chairs each, every deal played twice
//     with the chairs swapped, on the nightly's curated tables. Win
//     share, Wilson interval, Elo difference (botarena.RunStrength).
//  2. The strength suite's pass rate by area: unambiguous best-play
//     positions from real decision logs, asked of both policies
//     (internal/aiseat/suite/testdata/strength).
//
// It exits 1 when either says the current heuristic regressed: the
// strength interval lies wholly below even (and, with --fail-elo N, the
// Elo point estimate is at least N below the baseline), or the current
// policy passes fewer suite positions than the pin does.

// defaultStrengthSuiteDir is the strength suite, relative to server/.
const defaultStrengthSuiteDir = "internal/aiseat/suite/testdata/strength"

// suiteAreas are the strength suite's areas, in report order. Every
// position's FIRST tag is its area.
var suiteAreas = []string{"combat", "targeting", "mana", "multiplayer", "choice", "judged"}

type strengthOpts struct {
	tables    [][]string
	seeds     int
	seed      uint64
	parallel  int
	turns     int
	wall      time.Duration
	dump      string
	suiteDir  string
	noGames   bool
	noSuite   bool
	out       string
	printJSON bool
	baseline  botarena.SeatSpec
	current   botarena.SeatSpec
	failElo   float64
	tally     tallyFlags
	tablesArg string
}

func parseStrength(args []string, out io.Writer) (strengthOpts, error) {
	var o strengthOpts
	fs := flag.NewFlagSet("strength", flag.ContinueOnError)
	fs.SetOutput(out)
	tables := fs.String("tables", "curated", "curated (the nightly's three tables; needs a dump), wide (two tables of archetypes the curated ones lack; needs a dump), precon (six tables of precon-like decks, one Commander set each; needs a dump), all (curated then wide), synthetic (no dump), or explicit lineups: decks comma-separated, tables separated by ';'")
	fs.IntVar(&o.seeds, "seeds", 24, "deals per table; each is played twice, chairs swapped. A multiple of 4 balances turn order")
	fs.Uint64Var(&o.seed, "seed", 1000, "first deal's seed")
	fs.IntVar(&o.parallel, "parallel", runtime.NumCPU(), "games in flight at once (lockstep games are independent, so the result does not depend on it)")
	fs.IntVar(&o.turns, "turn-budget", 60, "stop a game that has not ended by this turn (a draw)")
	fs.DurationVar(&o.wall, "wall", 10*time.Minute, "per-game wall clock")
	fs.StringVar(&o.dump, "dump", "", "Scryfall bulk dump, needed by curated decks (default: $CMDCTRL_SCRYFALL_DUMP)")
	fs.StringVar(&o.suiteDir, "suite", defaultStrengthSuiteDir, "strength suite directory")
	fs.BoolVar(&o.noGames, "no-games", false, "skip the games; print only the suite report")
	fs.BoolVar(&o.noSuite, "no-suite", false, "skip the suite; print only the games report")
	fs.StringVar(&o.out, "out", "", "write strength.json and strength.md into this directory")
	fs.BoolVar(&o.printJSON, "json", false, "print the JSON report instead of Markdown")
	fs.Float64Var(&o.failElo, "fail-elo", 0, "exit 1 on the games only when the regression is significant AND the Elo point estimate is at least this many points below the baseline; 0 fails on significance alone (the nightly passes 100, see docs/bot-testing.md)")
	base := fs.String("baseline", botarena.PinnedContestant, "the games' opponent: heuristic-pinned (default), or any arena contestant, e.g. heuristic-baseline (the heuristic before S66)")
	cur := fs.String("current", "heuristic", "the games' current side: heuristic (default), or any heuristic arena contestant, e.g. heuristic-lookahead against --baseline heuristic")
	o.tally.register(fs)
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	o.tablesArg = *tables
	if fs.NArg() > 0 {
		return o, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	cspec, err := botarena.ParseContestant(strings.TrimSpace(*cur))
	if err != nil {
		return o, fmt.Errorf("--current: %w", err)
	}
	if cspec.Tier.NeedsModel() {
		return o, fmt.Errorf("--current %s needs a model; strength measures heuristic seats only", *cur)
	}
	o.current = cspec
	spec, err := botarena.ParseContestant(strings.TrimSpace(*base))
	if err != nil {
		return o, fmt.Errorf("--baseline: %w", err)
	}
	if spec.Tier.NeedsModel() {
		return o, fmt.Errorf("--baseline %s needs a model; strength measures heuristic seats only", *base)
	}
	o.baseline = spec
	switch strings.TrimSpace(*tables) {
	case "curated", "":
		o.tables = botarena.DefaultStrengthTables
	case "wide":
		o.tables = botarena.WideStrengthTables
	case "precon":
		o.tables = botarena.PreconStrengthTables
	case "all":
		o.tables = append(append([][]string(nil), botarena.DefaultStrengthTables...), botarena.WideStrengthTables...)
	case "synthetic":
		o.tables = botarena.SyntheticStrengthTables
	default:
		for _, t := range strings.Split(*tables, ";") {
			o.tables = append(o.tables, splitList(t))
		}
	}
	if o.seeds < 1 {
		return o, fmt.Errorf("--seeds must be at least 1, got %d", o.seeds)
	}
	if o.parallel < 1 {
		o.parallel = 1
	}
	o.dump = firstNonEmpty(o.dump, os.Getenv("CMDCTRL_SCRYFALL_DUMP"))
	if o.failElo < 0 {
		return o, fmt.Errorf("--fail-elo must be 0 or more, got %v", o.failElo)
	}
	if o.noGames && o.noSuite {
		return o, fmt.Errorf("--no-games and --no-suite leave nothing to run")
	}
	return o, nil
}

// strengthOutput is the JSON report: both halves.
type strengthOutput struct {
	Games *botarena.StrengthReport `json:"games,omitempty"`
	Suite *suiteAreaReport         `json:"suite,omitempty"`
}

func runStrength(args []string) int {
	o, err := parseStrength(args, os.Stderr)
	if err != nil {
		if err != flag.ErrHelp {
			fmt.Fprintf(os.Stderr, "boteval strength: %v\n", err)
			return 2
		}
		return 0
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var res strengthOutput
	if !o.noSuite {
		rep, err := strengthSuite(ctx, o.suiteDir, o.current)
		if err != nil {
			fmt.Fprintf(os.Stderr, "boteval strength: %v\n", err)
			return 1
		}
		res.Suite = &rep
	}
	if !o.noGames {
		sc := botarena.StrengthConfig{
			Baseline: o.baseline,
			Current:  o.current,
			Tables:   o.tables,
			Seeds:    o.seeds,
			Seed:     o.seed,
			Parallel: o.parallel,
			Base: botarena.Config{
				TurnBudget: o.turns,
				Wall:       o.wall,
				// The arena's declare-blockers hold costs wall clock and
				// (lockstep) is unused; off, as every pass has run it.
				Runner: aiseat.Config{BlockGrace: -1},
			},
			Progress: func(done, total int, g botarena.StrengthGame) {
				w := g.Winner
				if w == "" {
					w = "draw"
				}
				fmt.Fprintf(os.Stderr, "  game %d/%d table %d seed %d swapped=%v: %s at turn %d\n", done, total, g.Table, g.Seed, g.Swapped, w, g.Turns)
			},
		}
		if needsDump(o.tables) {
			idx := loadIndex(os.Stderr, o.dump)
			if idx == nil {
				fmt.Fprintln(os.Stderr, "boteval strength: curated decks need a Scryfall dump: pass --dump or set CMDCTRL_SCRYFALL_DUMP, or run --tables synthetic")
				return 2
			}
			sc.Base.Index = idx
		}
		fmt.Fprintf(os.Stderr, "strength: %s vs %s (the pin is %s), %d tables × %d deals × 2 seatings\n",
			o.current.Contestant(), o.baseline.Contestant(), pinned.Commit, len(o.tables), o.seeds)
		rep, err := botarena.RunStrength(ctx, sc)
		if err != nil {
			fmt.Fprintf(os.Stderr, "boteval strength: %v\n", err)
			return 1
		}
		res.Games = &rep
		o.tally.record(os.Stderr, "strength", strengthTallyEntries(o, rep)...)
	}

	md := strengthMarkdown(res)
	if o.printJSON {
		blob, _ := json.MarshalIndent(res, "", "  ")
		fmt.Println(string(blob))
	} else {
		fmt.Print(md)
	}
	if o.out != "" {
		if err := os.MkdirAll(o.out, 0o750); err != nil {
			fmt.Fprintf(os.Stderr, "boteval strength: %v\n", err)
			return 1
		}
		blob, _ := json.MarshalIndent(res, "", "  ")
		if err := os.WriteFile(filepath.Join(o.out, "strength.json"), append(blob, '\n'), 0o600); err != nil {
			fmt.Fprintf(os.Stderr, "boteval strength: %v\n", err)
			return 1
		}
		if err := os.WriteFile(filepath.Join(o.out, "strength.md"), []byte(md), 0o600); err != nil {
			fmt.Fprintf(os.Stderr, "boteval strength: %v\n", err)
			return 1
		}
	}
	code := 0
	if res.Games != nil && res.Games.RegressedBy(o.failElo) {
		d, _, _ := res.Games.Total.Elo()
		fmt.Fprintf(os.Stderr, "boteval strength: REGRESSION: the current heuristic wins significantly less than the baseline (%+.0f Elo)\n", d)
		code = 1
	} else if res.Games != nil && res.Games.Regressed() {
		d, _, _ := res.Games.Total.Elo()
		fmt.Fprintf(os.Stderr, "boteval strength: the current heuristic is significantly weaker (%+.0f Elo) but within --fail-elo %.0f; not failing\n", d, o.failElo)
	}
	if res.Suite != nil && res.Suite.Current.Agree < res.Suite.Baseline.Agree {
		fmt.Fprintf(os.Stderr, "boteval strength: REGRESSION: the current heuristic passes %d suite positions, the pinned one %d\n", res.Suite.Current.Agree, res.Suite.Baseline.Agree)
		code = 1
	}
	return code
}

func needsDump(tables [][]string) bool {
	for _, t := range tables {
		for _, d := range t {
			if d != "" && d != "battle" && !botarena.IsSynthetic(d) {
				return true
			}
		}
	}
	return false
}

// suiteAreaReport is the strength suite asked of both policies.
type suiteAreaReport struct {
	Dir      string       `json:"dir"`
	Current  suite.Report `json:"current"`
	Baseline suite.Report `json:"baseline"`
	// Areas is per area: positions, and how many each policy passes.
	Areas []areaRow `json:"areas"`
	// Misses are the positions the current policy fails, with the
	// position's note: the one-line why.
	Misses []missRow `json:"misses"`
}

type areaRow struct {
	Area     string `json:"area"`
	N        int    `json:"positions"`
	Current  int    `json:"current"`
	Baseline int    `json:"baseline"`
	// Known is how many of the area's current misses the suite's
	// known-misses/ lists (#6572); the rest are new.
	Known int `json:"known_misses"`
}

type missRow struct {
	ID     string `json:"id"`
	Area   string `json:"area"`
	Chose  string `json:"chose"`
	Why    string `json:"why"`
	Pinned bool   `json:"pinned_passes"`
	// Known: the suite's known-misses/ lists it.
	Known bool `json:"known"`
}

func strengthSuite(ctx context.Context, dir string, current botarena.SeatSpec) (suiteAreaReport, error) {
	positions, err := suite.Load(dir)
	if err != nil {
		return suiteAreaReport{}, err
	}
	if len(positions) == 0 {
		return suiteAreaReport{}, fmt.Errorf("no positions in %s", dir)
	}
	var opts tiers.Options
	if current.Variant == botarena.VariantLookahead {
		// The lookahead (#6642): the suite asks the current side's
		// policy, configured as the arena seats it.
		h := heuristic.LookaheadConfig()
		opts.Heuristic = &h
	}
	cur, err := tiers.New(tiers.Heuristic, opts)
	if err != nil {
		return suiteAreaReport{}, err
	}
	rep := suiteAreaReport{Dir: dir}
	rep.Current = suite.Run(ctx, positions, cur, suite.RunOptions{})
	rep.Baseline = suite.Run(ctx, positions, pinned.New().Policy, suite.RunOptions{})
	known, err := suite.KnownMisses(dir)
	if err != nil {
		return suiteAreaReport{}, err
	}
	rep.Areas, rep.Misses = byArea(positions, rep.Current, rep.Baseline, known)
	return rep, nil
}

// areaOf is a position's area: its first tag, when that is one of
// suiteAreas, else "other".
func areaOf(p suite.Position) string {
	if len(p.Tags) > 0 {
		for _, a := range suiteAreas {
			if p.Tags[0] == a {
				return a
			}
		}
	}
	return "other"
}

func byArea(positions []suite.Position, cur, base suite.Report, known map[string]string) ([]areaRow, []missRow) {
	byID := map[string]suite.Position{}
	for _, p := range positions {
		byID[p.ID] = p
	}
	basePass := map[string]bool{}
	for _, r := range base.Results {
		basePass[r.ID] = r.Outcome == suite.OutcomeAgree
	}
	rows := map[string]*areaRow{}
	var misses []missRow
	for _, r := range cur.Results {
		p := byID[r.ID]
		if !p.Labelled() {
			continue
		}
		a := areaOf(p)
		if rows[a] == nil {
			rows[a] = &areaRow{Area: a}
		}
		rows[a].N++
		if r.Outcome == suite.OutcomeAgree {
			rows[a].Current++
		} else {
			_, k := known[r.ID]
			if k {
				rows[a].Known++
			}
			misses = append(misses, missRow{ID: r.ID, Area: a, Chose: r.Label, Why: p.Note, Pinned: basePass[r.ID], Known: k})
		}
		if basePass[r.ID] {
			rows[a].Baseline++
		}
	}
	var out []areaRow
	for _, a := range append(append([]string(nil), suiteAreas...), "other") {
		if rows[a] != nil {
			out = append(out, *rows[a])
		}
	}
	sort.SliceStable(misses, func(i, j int) bool { return misses[i].Area < misses[j].Area })
	return out, misses
}

func strengthMarkdown(res strengthOutput) string {
	var b strings.Builder
	if res.Games != nil {
		b.WriteString(res.Games.Markdown())
		b.WriteString("\n")
	}
	if s := res.Suite; s != nil {
		fmt.Fprintf(&b, "## Strength suite — %d positions\n\n", s.Current.Labelled)
		fmt.Fprintf(&b, "- **current** (%s): %d of %d (%.0f%%)\n", tiers.Heuristic, s.Current.Agree, s.Current.Labelled, s.Current.AgreeRate()*100)
		fmt.Fprintf(&b, "- **pinned** (%s at `%s`): %d of %d (%.0f%%)\n\n", pinned.Name, pinned.Commit, s.Baseline.Agree, s.Baseline.Labelled, s.Baseline.AgreeRate()*100)
		b.WriteString("| area | positions | current | pinned | known misses | new misses |\n|---|---:|---:|---:|---:|---:|\n")
		for _, r := range s.Areas {
			fmt.Fprintf(&b, "| %s | %d | %d (%.0f%%) | %d (%.0f%%) | %d | %d |\n", r.Area, r.N, r.Current, ratio(r.Current, r.N), r.Baseline, ratio(r.Baseline, r.N), r.Known, r.N-r.Current-r.Known)
		}
		if len(s.Misses) > 0 {
			b.WriteString("\n**Positions the current heuristic misses** (known: listed in the suite's known-misses/)\n\n| position | area | chose | why the label is right | pinned passes | known |\n|---|---|---|---|:--:|:--:|\n")
			for _, m := range s.Misses {
				fmt.Fprintf(&b, "| `%s` | %s | %s | %s | %s | %s |\n", m.ID, m.Area, mdCell(m.Chose), mdCell(m.Why), yesNoMark(m.Pinned), yesNoMark(m.Known))
			}
		}
	}
	return b.String()
}

func ratio(a, n int) float64 {
	if n == 0 {
		return 0
	}
	return 100 * float64(a) / float64(n)
}

func mdCell(s string) string { return strings.ReplaceAll(s, "|", "\\|") }

func yesNoMark(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// strengthTallyEntries are a strength run's lines in the games tally
// (#8662), one per table size.
func strengthTallyEntries(o strengthOpts, rep botarena.StrengthReport) []gamestally.Entry {
	bySeats := map[int]int{}
	var sizes []int
	for _, g := range rep.Games {
		n := 0
		if g.Table >= 0 && g.Table < len(o.tables) {
			n = len(o.tables[g.Table])
		}
		if _, ok := bySeats[n]; !ok {
			sizes = append(sizes, n)
		}
		bySeats[n]++
	}
	sort.Ints(sizes)
	now, rev := time.Now(), tallyRev()
	out := make([]gamestally.Entry, 0, len(sizes))
	for _, n := range sizes {
		out = append(out, gamestally.Entry{
			Date: now, Tool: "strength", Rev: rev, Table: o.tablesArg, Seats: n, Games: bySeats[n],
			Note: o.current.Contestant() + " vs " + o.baseline.Contestant(),
		})
	}
	return out
}
