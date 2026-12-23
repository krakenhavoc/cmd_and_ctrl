package botarena

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/pinned"
)

// strength.go is the strength report (#3615): today's heuristic against
// a fixed opponent, the heuristic frozen at pinned.Commit, on the same
// deals, so that the five routines changing the heuristic at once add
// up in one number and a regression shows as a fall below the pin.
//
// # The design
//
// Every game seats two chairs of each policy, alternating, on one table
// of decks. Every seed is played TWICE: once with the current policy in
// chairs 0 and 2, once with it in chairs 1 and 3. Each policy therefore
// plays every deck on every deal, and the pair cancels the deck and the
// deal; the chairs rotate one place per seed (Order), so turn order
// cancels over four seeds. Games are lockstep, so a seed replays move
// for move.
//
// A game is ONE trial: exactly one of the two policies wins it (or it
// is a draw). The win share over decided games is therefore a
// proportion with null 0.5 and an honest Wilson interval, which a
// seat-game count is not (two chairs of one policy share a game). It is
// also the probability that a current chair outlasts a pinned chair, so
// the Elo-style rating difference is 400·log10(p/(1−p)), and its
// interval is the Wilson interval's ends put through the same formula.
//
// Two policies that are the same code (the day the pin is taken) play
// every pair as mirror images, and the report reads exactly 50%.

// StrengthCurrent and StrengthBaseline are the report's two sides.
const (
	StrengthCurrent  = "current"
	StrengthBaseline = "baseline"
)

// DefaultStrengthTables are the nightly's three curated tables
// (.github/workflows/e2e-nightly.yml): twelve decks real players use.
var DefaultStrengthTables = [][]string{
	{"mono-red-aggro", "simic-ramp", "esper-control", "mono-black-aristocrats"},
	{"mono-green-stompy", "mono-white-weenie", "boros-voltron", "wubrg-dragons"},
	{"mono-blue-artifacts", "izzet-spellslinger", "orzhov-aristocrats", "gruul-counters"},
}

// SyntheticStrengthTables need no Scryfall dump: the CI gate and a run
// on a machine without one.
var SyntheticStrengthTables = [][]string{
	{"battle", "tricks-battle", "battle", "answers-battle"},
}

// StrengthConfig is one strength run.
type StrengthConfig struct {
	// Current and Baseline are the two contestants. The zero values are
	// today's heuristic and heuristic-pinned.
	Current, Baseline SeatSpec
	// Tables are the deck lineups, four decks each (an even count of
	// chairs is required: two of each policy). "" or "battle" is the
	// synthetic battle deck.
	Tables [][]string
	// Seeds is how many deals per table. Each is played twice, so a
	// run is len(Tables)·Seeds·2 games. A multiple of the chair count
	// balances turn order.
	Seeds int
	// Seed is the first deal's seed.
	Seed uint64
	// Parallel is how many games play at once. Games are independent
	// and lockstep, so the result does not depend on it.
	Parallel int
	// Base carries the rest: Index (curated decks), TurnBudget, Wall,
	// Runner, Log. Seats, Games, Seed, Rotate and Lockstep are set here.
	Base Config
	// Progress, when set, is called after each game, from one goroutine
	// at a time.
	Progress func(done, total int, g StrengthGame)
}

// StrengthGame is one game of the run.
type StrengthGame struct {
	Table int    `json:"table"`
	Seed  uint64 `json:"seed"`
	// Swapped is true for the half of the pair with the current policy
	// in chairs 1 and 3.
	Swapped bool `json:"swapped"`
	// Winner is StrengthCurrent, StrengthBaseline or "" (a draw: the
	// turn budget, a stall or no single survivor).
	Winner string `json:"winner,omitempty"`
	// WinnerDeck is the deck the winning chair played.
	WinnerDeck string        `json:"winner_deck,omitempty"`
	Turns      int           `json:"turns"`
	Stalled    bool          `json:"stalled,omitempty"`
	Elapsed    time.Duration `json:"elapsed_ns"`
	// Decks is the deck per side, in chair order.
	CurrentDecks  []string `json:"current_decks"`
	BaselineDecks []string `json:"baseline_decks"`
}

// Side tallies one bucket of games from the current policy's side.
type Side struct {
	Games    int `json:"games"`
	Current  int `json:"current_wins"`
	Baseline int `json:"baseline_wins"`
	Draws    int `json:"draws"`
}

// Decided is the games with a winner.
func (s Side) Decided() int { return s.Current + s.Baseline }

// Share is the current policy's share of decided games.
func (s Side) Share() float64 {
	if s.Decided() == 0 {
		return math.NaN()
	}
	return float64(s.Current) / float64(s.Decided())
}

// CI is the Wilson 95% interval on Share.
func (s Side) CI() (lo, hi float64) { return Wilson(s.Current, s.Decided(), 1.96) }

// Elo is the rating difference current − baseline the share implies,
// with the interval's ends mapped the same way. A share of 0 or 1 maps
// to ∓Inf, which the report prints as such.
func (s Side) Elo() (d, lo, hi float64) {
	l, h := s.CI()
	return elo(s.Share()), elo(l), elo(h)
}

func elo(p float64) float64 {
	switch {
	case math.IsNaN(p):
		return math.NaN()
	case p <= 0:
		return math.Inf(-1)
	case p >= 1:
		return math.Inf(1)
	}
	return 400 * math.Log10(p/(1-p))
}

// Verdict reads the interval: "stronger", "weaker" or "no difference
// detectable".
func (s Side) Verdict() string {
	if s.Decided() == 0 {
		return "no decided games"
	}
	lo, hi := s.CI()
	switch {
	case lo > 0.5:
		return "stronger"
	case hi < 0.5:
		return "weaker"
	}
	return "no difference detectable"
}

func (s *Side) add(g StrengthGame) {
	s.Games++
	switch g.Winner {
	case StrengthCurrent:
		s.Current++
	case StrengthBaseline:
		s.Baseline++
	default:
		s.Draws++
	}
}

// DeckSide is one deck: how often the winning chair played it, for
// each policy, out of the games each policy held it.
type DeckSide struct {
	Deck string `json:"deck"`
	// Held is how many games each side had this deck in one chair.
	Held int `json:"held"`
	// CurrentWins and BaselineWins are wins BY THIS DECK in those games.
	CurrentWins  int `json:"current_wins"`
	BaselineWins int `json:"baseline_wins"`
}

// Pairs counts how the two games of one deal came out.
type Pairs struct {
	// BothCurrent and BothBaseline: the same policy won both halves —
	// the deal swung on the policy, not on the deck or the chair.
	BothCurrent  int `json:"both_current"`
	BothBaseline int `json:"both_baseline"`
	// Mirror: each policy won one half, the deck or chair decided it.
	Mirror int `json:"mirror"`
	// WithDraw: at least one half was a draw.
	WithDraw int `json:"with_draw"`
}

// StrengthReport is the whole run.
type StrengthReport struct {
	Current  string     `json:"current"`
	Baseline string     `json:"baseline"`
	Pin      string     `json:"pin,omitempty"`
	Revision string     `json:"revision,omitempty"`
	Tables   [][]string `json:"tables"`
	Seeds    int        `json:"seeds"`
	Seed     uint64     `json:"seed"`
	Turns    int        `json:"turn_budget"`

	Total   Side       `json:"total"`
	ByTable []Side     `json:"by_table"`
	ByDeck  []DeckSide `json:"by_deck"`
	Pairs   Pairs      `json:"pairs"`
	// MeanTurns is over decided games, per winning side.
	MeanTurnsCurrent  float64 `json:"mean_turns_current_wins"`
	MeanTurnsBaseline float64 `json:"mean_turns_baseline_wins"`
	Stalls            int     `json:"stalls"`

	Games   []StrengthGame `json:"games"`
	Elapsed time.Duration  `json:"elapsed_ns"`
}

// Regressed reports whether the current policy is significantly weaker
// than the baseline: the top of the 95% interval is below even.
func (r StrengthReport) Regressed() bool {
	return r.Total.Decided() > 0 && r.Total.Verdict() == "weaker"
}

// RegressedBy reports a regression big enough to act on: Regressed, and
// the Elo point estimate at least minElo below the baseline. A minElo of
// 0 or less is Regressed alone. The nightly (#6571) fails on this with
// the threshold docs/bot-testing.md names, so that a significant but
// small shift on one fixed set of deals does not turn every later night
// red.
func (r StrengthReport) RegressedBy(minElo float64) bool {
	if !r.Regressed() {
		return false
	}
	if minElo <= 0 {
		return true
	}
	d, _, _ := r.Total.Elo()
	return d <= -minElo
}

type strengthJob struct {
	table   int
	seed    uint64
	rot     int
	swapped bool
}

// RunStrength plays the run and builds the report.
func RunStrength(ctx context.Context, sc StrengthConfig) (StrengthReport, error) {
	if sc.Current.Tier == "" {
		sc.Current = SeatSpec{Tier: "heuristic"}
	}
	if sc.Baseline.Tier == "" {
		sc.Baseline = SeatSpec{Tier: "heuristic", Variant: VariantPinned}
	}
	if len(sc.Tables) == 0 {
		return StrengthReport{}, errors.New("botarena: strength: no tables")
	}
	n := len(sc.Tables[0])
	for i, t := range sc.Tables {
		if len(t) != n || n < 2 || n%2 != 0 {
			return StrengthReport{}, fmt.Errorf("botarena: strength: table %d has %d decks; every table needs the same even number (two chairs per policy)", i, len(t))
		}
	}
	if sc.Seeds < 1 {
		return StrengthReport{}, errors.New("botarena: strength: seeds must be at least 1")
	}
	if sc.Parallel < 1 {
		sc.Parallel = 1
	}
	base := strengthBase(sc.Base)
	// Validate every lineup once, up front, rather than failing a
	// worker half-way through.
	for ti := range sc.Tables {
		for _, swapped := range []bool{false, true} {
			cfg := base
			cfg.Seats = strengthSeats(sc, ti, swapped)
			if err := cfg.withDefaults().Validate(); err != nil {
				return StrengthReport{}, err
			}
		}
	}

	var jobs []strengthJob
	for ti := range sc.Tables {
		for i := 0; i < sc.Seeds; i++ {
			for _, swapped := range []bool{false, true} {
				jobs = append(jobs, strengthJob{table: ti, seed: sc.Seed + uint64(i), rot: i, swapped: swapped})
			}
		}
	}
	started := time.Now()
	games := make([]StrengthGame, len(jobs))
	var (
		mu    sync.Mutex
		done  int
		first error
		wg    sync.WaitGroup
	)
	next := make(chan int)
	for w := 0; w < sc.Parallel; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range next {
				g, err := playStrength(ctx, sc, base, jobs[idx])
				mu.Lock()
				if err != nil && first == nil {
					first = err
				}
				games[idx] = g
				done++
				if sc.Progress != nil && err == nil {
					sc.Progress(done, len(jobs), g)
				}
				mu.Unlock()
			}
		}()
	}
feed:
	for i := range jobs {
		mu.Lock()
		stop := first != nil
		mu.Unlock()
		if stop {
			break
		}
		select {
		case next <- i:
		case <-ctx.Done():
			break feed
		}
	}
	close(next)
	wg.Wait()
	if first != nil {
		return StrengthReport{}, first
	}
	if err := ctx.Err(); err != nil {
		return StrengthReport{}, err
	}
	rep := summariseStrength(sc, games)
	rep.Elapsed = time.Since(started)
	rep.Revision = revision()
	rep.Turns = base.withDefaults().TurnBudget
	return rep, nil
}

// strengthBase is the Config every game of a strength run starts from:
// sc.Base, lockstep and rotated, one game at a time.
//
// #7387: a lockstep game's moves may not depend on how busy the machine
// is. The heuristic reads its window's deadline (MaxThink, two seconds
// for the tier) in its plan, rank and lookahead loops and stops early
// once it has passed, so a window that ran long on a loaded box would
// choose from part of its list. Strength seats are heuristic seats only
// (there is no model to wait for), so unless the caller set one the
// deadline is the game's own wall clock, which bounds every window
// anyway: a game that reaches it is stopped, not played differently.
func strengthBase(b Config) Config {
	b.Lockstep = true
	b.Rotate = true
	b.Games = 1
	if b.Runner.MaxThink <= 0 {
		b.Runner.MaxThink = b.withDefaults().Wall
	}
	return b
}

// strengthSeats is the lineup: the current policy in the even chairs,
// or the odd ones when swapped.
func strengthSeats(sc StrengthConfig, table int, swapped bool) []SeatSpec {
	decks := sc.Tables[table]
	seats := make([]SeatSpec, len(decks))
	for k, d := range decks {
		cur := k%2 == 0
		if swapped {
			cur = !cur
		}
		spec := sc.Baseline
		spec.Name = StrengthBaseline
		if cur {
			spec = sc.Current
			spec.Name = StrengthCurrent
		}
		if d == "battle" {
			d = ""
		}
		spec.Deck = d
		seats[k] = spec
	}
	return seats
}

func playStrength(ctx context.Context, sc StrengthConfig, base Config, j strengthJob) (StrengthGame, error) {
	cfg := base
	cfg.Seats = strengthSeats(sc, j.table, j.swapped)
	cfg = cfg.withDefaults()
	res, err := Play(ctx, cfg, j.seed, Order(len(cfg.Seats), j.rot, true))
	g := StrengthGame{Table: j.table, Seed: j.seed, Swapped: j.swapped}
	if err != nil {
		return g, fmt.Errorf("botarena: strength: table %d seed %d: %w", j.table, j.seed, err)
	}
	g.Turns = res.Turns
	g.Stalled = res.Stalled
	g.Elapsed = res.Elapsed
	for _, s := range cfg.Seats {
		d := s.Deck
		if d == "" {
			d = "battle"
		}
		if s.Name == StrengthCurrent {
			g.CurrentDecks = append(g.CurrentDecks, d)
		} else {
			g.BaselineDecks = append(g.BaselineDecks, d)
		}
	}
	if res.Winner >= 0 {
		for _, s := range res.Seats {
			if s.Position == res.Winner {
				g.Winner = s.Spec.Name
				g.WinnerDeck = s.Spec.Deck
				if g.WinnerDeck == "" {
					g.WinnerDeck = "battle"
				}
			}
		}
	}
	return g, nil
}

func summariseStrength(sc StrengthConfig, games []StrengthGame) StrengthReport {
	rep := StrengthReport{
		Current:  sc.Current.Contestant(),
		Baseline: sc.Baseline.Contestant(),
		Tables:   sc.Tables,
		Seeds:    sc.Seeds,
		Seed:     sc.Seed,
		ByTable:  make([]Side, len(sc.Tables)),
		Games:    games,
	}
	if sc.Baseline.Variant == VariantPinned {
		rep.Pin = pinnedCommit()
	}
	decks := map[string]*DeckSide{}
	deck := func(d string) *DeckSide {
		if decks[d] == nil {
			decks[d] = &DeckSide{Deck: d}
		}
		return decks[d]
	}
	type key struct {
		table int
		seed  uint64
	}
	pairs := map[key][]string{}
	var turnsC, turnsB, nC, nB int
	for _, g := range games {
		rep.Total.add(g)
		rep.ByTable[g.Table].add(g)
		if g.Stalled {
			rep.Stalls++
		}
		for _, d := range g.CurrentDecks {
			ds := deck(d)
			ds.Held++
			if g.Winner == StrengthCurrent && g.WinnerDeck == d {
				ds.CurrentWins++
			}
		}
		for _, d := range g.BaselineDecks {
			ds := deck(d)
			if g.Winner == StrengthBaseline && g.WinnerDeck == d {
				ds.BaselineWins++
			}
		}
		switch g.Winner {
		case StrengthCurrent:
			turnsC += g.Turns
			nC++
		case StrengthBaseline:
			turnsB += g.Turns
			nB++
		}
		k := key{g.Table, g.Seed}
		pairs[k] = append(pairs[k], g.Winner)
	}
	for _, w := range pairs {
		if len(w) != 2 {
			continue
		}
		switch {
		case w[0] == "" || w[1] == "":
			rep.Pairs.WithDraw++
		case w[0] == w[1] && w[0] == StrengthCurrent:
			rep.Pairs.BothCurrent++
		case w[0] == w[1]:
			rep.Pairs.BothBaseline++
		default:
			rep.Pairs.Mirror++
		}
	}
	if nC > 0 {
		rep.MeanTurnsCurrent = float64(turnsC) / float64(nC)
	}
	if nB > 0 {
		rep.MeanTurnsBaseline = float64(turnsB) / float64(nB)
	}
	for _, ds := range decks {
		rep.ByDeck = append(rep.ByDeck, *ds)
	}
	sort.Slice(rep.ByDeck, func(i, j int) bool { return rep.ByDeck[i].Deck < rep.ByDeck[j].Deck })
	return rep
}

// Markdown renders the report block for a PR or docs/.
func (r StrengthReport) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Strength — %s vs %s\n\n", r.Current, r.Baseline)
	if r.Pin != "" {
		fmt.Fprintf(&b, "- **baseline**: the heuristic pinned at `%s`\n", r.Pin)
	}
	if r.Revision != "" {
		fmt.Fprintf(&b, "- **revision**: `%s`\n", r.Revision)
	}
	fmt.Fprintf(&b, "- **games**: %d (%d tables × %d deals × 2 seatings), seeds %d–%d, lockstep, rotation, turn budget %d\n",
		r.Total.Games, len(r.Tables), r.Seeds, r.Seed, r.Seed+uint64(r.Seeds)-1, r.Turns)
	fmt.Fprintf(&b, "- **stalls**: %d, **elapsed**: %s\n\n", r.Stalls, r.Elapsed.Round(time.Second))

	lo, hi := r.Total.CI()
	d, elo1, elo2 := r.Total.Elo()
	fmt.Fprintf(&b, "**%s: %s wins %d of %d decided games, %s (95%% CI %s–%s); Elo %s (%s to %s).**\n\n",
		r.Total.Verdict(), r.Current, r.Total.Current, r.Total.Decided(), pct(r.Total.Share()), pct(lo), pct(hi),
		signedElo(d), signedElo(elo1), signedElo(elo2))

	b.WriteString("| table | games | current wins | baseline wins | draws | current share | 95% CI | Elo |\n|---|---:|---:|---:|---:|---:|---|---:|\n")
	for i, s := range r.ByTable {
		l, h := s.CI()
		e, _, _ := s.Elo()
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d | %s | %s–%s | %s |\n",
			strings.Join(r.Tables[i], ", "), s.Games, s.Current, s.Baseline, s.Draws, pct(s.Share()), pct(l), pct(h), signedElo(e))
	}
	l2, h2 := r.Total.CI()
	fmt.Fprintf(&b, "| **all** | %d | %d | %d | %d | %s | %s–%s | %s |\n\n",
		r.Total.Games, r.Total.Current, r.Total.Baseline, r.Total.Draws, pct(r.Total.Share()), pct(l2), pct(h2), signedElo(d))

	b.WriteString("| deck | games held by each side | wins, current holding it | wins, baseline holding it |\n|---|---:|---:|---:|\n")
	for _, ds := range r.ByDeck {
		fmt.Fprintf(&b, "| %s | %d | %d | %d |\n", ds.Deck, ds.Held, ds.CurrentWins, ds.BaselineWins)
	}
	fmt.Fprintf(&b, "\n- **pairs** (the two seatings of one deal): same policy won both %d (current %d, baseline %d), split %d, with a draw %d\n",
		r.Pairs.BothCurrent+r.Pairs.BothBaseline, r.Pairs.BothCurrent, r.Pairs.BothBaseline, r.Pairs.Mirror, r.Pairs.WithDraw)
	fmt.Fprintf(&b, "- **mean turns of a win**: current %.1f, baseline %.1f\n\n", r.MeanTurnsCurrent, r.MeanTurnsBaseline)
	b.WriteString("*A game is one trial: two chairs of each policy, exactly one winner. The share is over decided games against a null of 50%; the Elo difference is 400·log10(p/(1−p)), the chance a current chair outlasts a pinned one, with the interval's ends mapped the same way. Every deal is played twice with the policies' chairs swapped, so each side plays every deck on every deal.*\n")
	return b.String()
}

func signedElo(v float64) string {
	switch {
	case math.IsNaN(v):
		return "—"
	case math.IsInf(v, 1):
		return "+∞"
	case math.IsInf(v, -1):
		return "−∞"
	}
	return fmt.Sprintf("%+.0f", v)
}

func pinnedCommit() string { return pinned.Commit + " (" + pinned.CommitDate + ")" }
