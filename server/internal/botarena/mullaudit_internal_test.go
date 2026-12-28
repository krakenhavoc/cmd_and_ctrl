package botarena

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mullaudit_internal_test.go is #3615 mull1's audit of the heuristic's
// keep and mulligan decisions on the precon tables. Opt in:
//
//	MULLAUDIT=1 CMDCTRL_SCRYFALL_DUMP=<dump> MULLAUDIT_OUT=<file.jsonl> \
//	  go test ./internal/botarena/ -run TestMulliganAudit -v -timeout 4h
//
// Each base game is all-heuristic, lockstep and rotated. Then, for each
// seat, it replays the same seed and seating with that one seat forced
// the other way at one mulligan window: a mulligan it took is kept, and
// a marginal keep (two or fewer lands, five or more, or no spell its
// lands' colours cast by three mana) is mulliganed. Lockstep makes the
// game before that window identical, so each pair compares one hand
// kept against the same hand thrown back.
//
// MULLAUDIT_SEED (155000), MULLAUDIT_GAMES (8 per table), MULLAUDIT_PAR
// (4) and MULLAUDIT_VARIANT (an arena variant for every seat) tune it;
// MULLAUDIT_NOCF=1 skips the replays, and MULLAUDIT_JOBS
// (table:game:pos:k:to,...) replays only the windows named.

type mullCard struct {
	Name     string   `json:"name"`
	Cost     string   `json:"cost,omitempty"`
	Type     string   `json:"type"`
	Produced []string `json:"produced,omitempty"`
	ManaCost []string `json:"ab_cost,omitempty"`
	Ramp     bool     `json:"ramp,omitempty"`
}

type mullWindow struct {
	Size     int        `json:"size"`
	Taken    int        `json:"taken"`
	Bottom   int        `json:"bottom"`
	Next     int        `json:"next"`
	Hand     []mullCard `json:"hand"`
	Choice   string     `json:"choice"`
	Reason   string     `json:"reason"`
	Forced   bool       `json:"forced,omitempty"`
	Lands    int        `json:"lands"`
	Marginal bool       `json:"marginal,omitempty"`
}

type mullSeat struct {
	Run       string       `json:"run"` // "base" or "cf"
	Seed      uint64       `json:"seed"`
	Table     int          `json:"table"`
	Pos       int          `json:"pos"`
	Deck      string       `json:"deck"`
	ForceAt   int          `json:"force_at"` // window index forced, -1 base
	ForceTo   string       `json:"force_to,omitempty"`
	Windows   []mullWindow `json:"windows"`
	Bottomed  []string     `json:"bottomed,omitempty"`
	Kept      []string     `json:"kept,omitempty"`
	LandTurn  []bool       `json:"land_turn"` // own turns 1..6
	CastTurn  []int        `json:"cast_turn"` // casts per own turn 1..6
	FirstCast int          `json:"first_cast"`
	TurnState []turnSnap   `json:"turn_state,omitempty"` // own turns 1..8, at the first decision
	Commander string       `json:"commander,omitempty"`
	Win       bool         `json:"win"`
	Winner    int          `json:"winner"`
	Rounds    int          `json:"rounds"`
	Elim      bool         `json:"elim"`
}

// mullWatch observes every seat of one game.
type mullWatch struct {
	mu    sync.Mutex
	seats map[string]*mullSeatWatch
}

type turnSnap struct {
	BFLands   int `json:"bf_lands"`
	HandLands int `json:"hand_lands"`
	HandSpell int `json:"hand_spells"`
}

type mullSeatWatch struct {
	rec      mullSeat
	kept     bool
	turns    []int
	land     map[int]bool
	casts    map[int]int
	preTurn  bool
	keptHand []protocol.CardView
}

func handCards(h []protocol.CardView) []mullCard {
	out := make([]mullCard, 0, len(h))
	for i := range h {
		c := &h[i]
		mc := mullCard{Name: c.Name, Cost: c.ManaCost, Type: c.TypeLine}
		for _, ab := range c.ManaAbilities {
			if ab.TapCost && !ab.SacrificeCost && !ab.AddsNoMana {
				mc.Produced = append(mc.Produced, ab.Produced)
				mc.ManaCost = append(mc.ManaCost, ab.ManaCost)
			}
		}
		if c.Purpose != nil && c.Purpose.Lands > 0 {
			mc.Ramp = true
		}
		out = append(out, mc)
	}
	return out
}

func (w *mullWatch) Observe(ev aiseat.DecisionEvent) {
	w.mu.Lock()
	defer w.mu.Unlock()
	sw := w.seats[ev.Seat.String()]
	if sw == nil {
		return
	}
	v := &ev.Input.View
	m, ok := dispatchedMove(ev)
	if !ok {
		return
	}
	var me *protocol.PlayerView
	for i := range v.Seats {
		if v.Seats[i].ID == ev.Seat.String() {
			me = &v.Seats[i]
		}
	}
	if m.Kind == legal.KindMulligan && me != nil {
		mw := mullWindow{Size: len(me.Hand.Cards), Taken: me.MulligansTaken, Bottom: me.MulliganBottom,
			Hand: handCards(me.Hand.Cards), Choice: m.Type, Reason: ev.Reason}
		for i := range ev.Input.Moves {
			if ev.Input.Moves[i].Type == legal.TypeMulligan {
				var mp struct {
					HandSize int `json:"hand_size"`
				}
				_ = json.Unmarshal(ev.Input.Moves[i].Params, &mp)
				mw.Next = mp.HandSize
			}
		}
		mw.Lands, mw.Marginal = marginalHand(me.Hand.Cards)
		if strings.HasPrefix(ev.Reason, "forced:") {
			mw.Forced = true
		}
		sw.rec.Windows = append(sw.rec.Windows, mw)
		if m.Type == legal.TypeKeepHand {
			sw.kept = true
			sw.preTurn = true
			sw.keptHand = append([]protocol.CardView(nil), me.Hand.Cards...)
		}
		return
	}
	as := v.Turn.ActiveSeat
	mine := as >= 0 && as < len(v.Seats) && v.Seats[as].ID == ev.Seat.String()
	if sw.preTurn && m.Kind == legal.KindChoice {
		sw.rec.Bottomed = append(sw.rec.Bottomed, m.Label)
	}
	if !mine {
		return
	}
	if sw.preTurn && me != nil {
		sw.preTurn = false
		for i := range me.Command.Cards {
			sw.rec.Commander = me.Command.Cards[i].Name + " " + me.Command.Cards[i].ManaCost
		}
		for i := range me.Hand.Cards {
			sw.rec.Kept = append(sw.rec.Kept, me.Hand.Cards[i].Name)
		}
	}
	seq := v.Turn.Seq
	if n := len(sw.turns); n == 0 || sw.turns[n-1] != seq {
		sw.turns = append(sw.turns, seq)
	}
	own := len(sw.turns)
	if len(sw.rec.TurnState) < own && own <= 8 && me != nil {
		ts := turnSnap{}
		for i := range v.Battlefield.Cards {
			c := &v.Battlefield.Cards[i]
			if c.Controller == ev.Seat.String() && strings.Contains(c.TypeLine, "Land") {
				ts.BFLands++
			}
		}
		for i := range me.Hand.Cards {
			if strings.Contains(me.Hand.Cards[i].TypeLine, "Land") {
				ts.HandLands++
			} else {
				ts.HandSpell++
			}
		}
		sw.rec.TurnState = append(sw.rec.TurnState, ts)
	}
	switch m.Kind {
	case legal.KindLand:
		sw.land[own] = true
	case legal.KindCast:
		sw.casts[own]++
	}
}

// marginalHand: lands, and whether a keep of it is marginal enough to
// replay as a mulligan.
func marginalHand(h []protocol.CardView) (int, bool) {
	lands := 0
	have := map[rune]int{}
	wild := 0
	for i := range h {
		c := &h[i]
		if !strings.Contains(c.TypeLine, "Land") {
			continue
		}
		lands++
		any := false
		for _, ab := range c.ManaAbilities {
			for _, r := range ab.Produced {
				if strings.ContainsRune("WUBRG", r) {
					have[r]++
					any = true
				}
			}
			if strings.Contains(strings.ToLower(ab.Label), "any") {
				wild++
				any = true
			}
		}
		if len(c.ManaAbilities) == 0 && !any {
			wild++
		}
	}
	castable := false
	for i := range h {
		c := &h[i]
		if strings.Contains(c.TypeLine, "Land") || c.ManaCost == "" {
			continue
		}
		mv := 0
		gap := 0
		need := map[rune]int{}
		for _, tok := range strings.Split(strings.NewReplacer("{", "", "}", " ").Replace(c.ManaCost), " ") {
			if tok == "" {
				continue
			}
			if n, err := strconv.Atoi(tok); err == nil {
				mv += n
				continue
			}
			mv++
			if r := rune(tok[0]); len(tok) == 1 && strings.ContainsRune("WUBRG", r) {
				need[r]++
			}
		}
		for r, n := range need {
			if d := n - have[r]; d > 0 {
				gap += d
			}
		}
		if mv <= 3 && gap <= wild {
			castable = true
		}
	}
	return lands, lands <= 2 || lands >= 5 || !castable
}

func (sw *mullSeatWatch) finish(res GameResult, pos int) mullSeat {
	r := sw.rec
	r.LandTurn = make([]bool, 6)
	r.CastTurn = make([]int, 6)
	r.FirstCast = -1
	for t := 1; t <= 6; t++ {
		r.LandTurn[t-1] = sw.land[t]
		r.CastTurn[t-1] = sw.casts[t]
	}
	for t := 1; t <= len(sw.turns); t++ {
		if sw.casts[t] > 0 {
			r.FirstCast = t
			break
		}
	}
	r.Winner = res.Winner
	r.Win = res.Winner == pos
	r.Rounds = res.Turns
	if pos < len(res.Seats) {
		r.Elim = res.Seats[pos].Eliminated
	}
	return r
}

// forceMull forces the chair's k-th mulligan window to `to`.
type forceMull struct {
	inner aiseat.Policy
	k     int
	to    string
	mu    sync.Mutex
	seen  int
}

func (f *forceMull) Name() string          { return f.inner.Name() }
func (f *forceMull) Unwrap() aiseat.Policy { return f.inner }

func (f *forceMull) force(in aiseat.Input) (aiseat.Decision, bool) {
	isMull := false
	for i := range in.Moves {
		if in.Moves[i].Kind == legal.KindMulligan {
			isMull = true
		}
	}
	if !isMull {
		return aiseat.Decision{}, false
	}
	f.mu.Lock()
	n := f.seen
	f.seen++
	f.mu.Unlock()
	if n != f.k {
		return aiseat.Decision{}, false
	}
	for i := range in.Moves {
		if in.Moves[i].Type == f.to {
			return aiseat.Decision{Index: i, Reason: "forced: " + f.to}, true
		}
	}
	return aiseat.Decision{}, false
}

func (f *forceMull) Decide(ctx context.Context, in aiseat.Input) (aiseat.Decision, error) {
	if d, ok := f.force(in); ok {
		return d, nil
	}
	return f.inner.Decide(ctx, in)
}

func (f *forceMull) DecideTraced(ctx context.Context, in aiseat.Input) (aiseat.Decision, aiseat.Trace, error) {
	if d, ok := f.force(in); ok {
		return d, aiseat.Trace{HeuristicIndex: aiseat.Decline}, nil
	}
	if t, ok := aiseat.Capability[aiseat.Tracer](f.inner); ok {
		return t.DecideTraced(ctx, in)
	}
	d, err := f.inner.Decide(ctx, in)
	return d, aiseat.Trace{HeuristicIndex: aiseat.Decline}, err
}

type mullJob struct {
	table int
	seed  uint64
	game  int
	pos   int // forced chair, -1 base
	k     int
	to    string
}

func TestMulliganAudit(t *testing.T) {
	if os.Getenv("MULLAUDIT") == "" {
		t.Skip("mulligan audit: set MULLAUDIT=1 to run")
	}
	dump := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if dump == "" {
		t.Skip("needs CMDCTRL_SCRYFALL_DUMP")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(dump); err != nil {
		t.Fatal(err)
	}
	envInt := func(k string, d int) int {
		if s := os.Getenv(k); s != "" {
			n, err := strconv.Atoi(s)
			if err != nil {
				t.Fatal(err)
			}
			return n
		}
		return d
	}
	seed0 := uint64(envInt("MULLAUDIT_SEED", 155000))
	games := envInt("MULLAUDIT_GAMES", 8)
	par := envInt("MULLAUDIT_PAR", 4)
	cfOn := os.Getenv("MULLAUDIT_NOCF") == ""
	variant := os.Getenv("MULLAUDIT_VARIANT")
	tables := PreconStrengthTables
	if spec := os.Getenv("MULLAUDIT_TABLES"); spec != "" {
		tables = nil
		for _, k := range strings.Split(spec, ",") {
			switch k {
			case "precon":
				tables = append(tables, PreconStrengthTables...)
			case "curated":
				tables = append(tables, DefaultStrengthTables...)
			case "wide":
				tables = append(tables, WideStrengthTables...)
			case "standard":
				// 1v1 Standard (bot267): 60 cards, 20 life, no free
				// mulligan. Both mirrors and the cross pairing.
				const gr, og = "standard-goblin-rush", "standard-overgrowth"
				tables = append(tables, []string{gr, og}, []string{gr, gr}, []string{og, og})
				// The two-colour arena deck (#9506), so the keep
				// rule's colour checks have a hand to fire on: its
				// mirror and both crosses.
				const br = "arena-standard-boros"
				tables = append(tables, []string{br, br}, []string{br, gr}, []string{br, og})
			case "standard-boros":
				const br = "arena-standard-boros"
				tables = append(tables, []string{br, br}, []string{br, "standard-goblin-rush"}, []string{br, "standard-overgrowth"})
			}
		}
	}
	out, err := os.Create(os.Getenv("MULLAUDIT_OUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	var outMu sync.Mutex
	enc := json.NewEncoder(out)

	play := func(j mullJob) ([]mullSeat, error) {
		n := len(tables[j.table])
		seats := make([]SeatSpec, n)
		for i, d := range tables[j.table] {
			seats[i] = SeatSpec{Tier: tiers.Heuristic, Deck: d, Variant: variant}
		}
		cfg := Config{Seats: seats, Games: 1, Seed: j.seed, Lockstep: true, Rotate: true, Index: idx,
			TurnBudget: 60, Wall: 20 * time.Minute}
		if n == 2 {
			cfg.StartingLife = 20
		}
		cfg.Runner.BlockGrace = -1
		order := Order(n, j.game, true)
		w := &mullWatch{seats: map[string]*mullSeatWatch{}}
		if j.pos >= 0 {
			cfg.wrapSeat = func(pos int, p aiseat.Policy) aiseat.Policy {
				if pos != j.pos {
					return p
				}
				return &forceMull{inner: p, k: j.k, to: j.to}
			}
		}
		// The watch learns the seat ids from the first view: register
		// lazily through a wrapper observer.
		lazy := &lazyMull{w: w}
		cfg.Runner.Observer = lazy
		res, err := Play(context.Background(), cfg, j.seed, order)
		if err != nil {
			return nil, err
		}
		var outSeats []mullSeat
		for pos := 0; pos < n; pos++ {
			if j.pos >= 0 && pos != j.pos {
				continue
			}
			sw := lazy.byPos[pos]
			if sw == nil {
				continue
			}
			r := sw.finish(res, pos)
			r.Seed, r.Table, r.Pos, r.Deck = j.seed, j.table, pos, tables[j.table][order[pos]]
			r.ForceAt, r.ForceTo, r.Run = -1, "", "base"
			if j.pos >= 0 {
				r.ForceAt, r.ForceTo, r.Run = j.k, j.to, "cf"
			}
			outSeats = append(outSeats, r)
		}
		return outSeats, nil
	}

	jobs := make(chan mullJob)
	var wg sync.WaitGroup
	var cfJobs []mullJob
	var cfMu sync.Mutex
	worker := func() {
		defer wg.Done()
		for j := range jobs {
			recs, err := play(j)
			if err != nil {
				t.Errorf("seed %d table %d: %v", j.seed, j.table, err)
				continue
			}
			outMu.Lock()
			for _, r := range recs {
				_ = enc.Encode(r)
			}
			outMu.Unlock()
			if j.pos >= 0 || !cfOn {
				continue
			}
			cfMu.Lock()
			for _, r := range recs {
				for k, mw := range r.Windows {
					switch {
					case mw.Choice == legal.TypeMulligan:
						cfJobs = append(cfJobs, mullJob{table: j.table, seed: j.seed, game: j.game, pos: r.Pos, k: k, to: legal.TypeKeepHand})
					case mw.Choice == legal.TypeKeepHand && mw.Marginal && mw.Next > 0 && mw.Next >= 6:
						cfJobs = append(cfJobs, mullJob{table: j.table, seed: j.seed, game: j.game, pos: r.Pos, k: k, to: legal.TypeMulligan})
					}
				}
			}
			cfMu.Unlock()
		}
	}
	for i := 0; i < par; i++ {
		wg.Add(1)
		go worker()
	}
	if spec := os.Getenv("MULLAUDIT_JOBS"); spec != "" {
		// table:game:pos:k:to, comma-separated: replay chosen windows
		// only (pos -1 is the base game), with no further replays.
		cfOn = false
		for _, f := range strings.Split(spec, ",") {
			p := strings.Split(f, ":")
			if len(p) != 5 {
				t.Fatalf("MULLAUDIT_JOBS: %q", f)
			}
			ti, _ := strconv.Atoi(p[0])
			g, _ := strconv.Atoi(p[1])
			pos, _ := strconv.Atoi(p[2])
			k, _ := strconv.Atoi(p[3])
			jobs <- mullJob{table: ti, seed: seed0 + uint64(ti*1000+g), game: g, pos: pos, k: k, to: p[4]}
		}
	} else {
		for g := 0; g < games; g++ {
			for ti := range tables {
				jobs <- mullJob{table: ti, seed: seed0 + uint64(ti*1000+g), game: g, pos: -1}
			}
		}
	}
	close(jobs)
	wg.Wait()
	t.Logf("base done; %d counterfactual games", len(cfJobs))
	jobs = make(chan mullJob)
	for i := 0; i < par; i++ {
		wg.Add(1)
		go worker()
	}
	for _, j := range cfJobs {
		jobs <- j
	}
	close(jobs)
	wg.Wait()
}

// lazyMull registers each seat on its first event, by its position in
// the view.
type lazyMull struct {
	w     *mullWatch
	mu    sync.Mutex
	byPos map[int]*mullSeatWatch
}

func (l *lazyMull) Observe(ev aiseat.DecisionEvent) {
	l.mu.Lock()
	if l.byPos == nil {
		l.byPos = map[int]*mullSeatWatch{}
	}
	id := ev.Seat.String()
	l.w.mu.Lock()
	if l.w.seats[id] == nil {
		for i := range ev.Input.View.Seats {
			if ev.Input.View.Seats[i].ID == id {
				sw := &mullSeatWatch{land: map[int]bool{}, casts: map[int]int{}}
				l.w.seats[id] = sw
				l.byPos[i] = sw
			}
		}
	}
	l.w.mu.Unlock()
	l.mu.Unlock()
	l.w.Observe(ev)
}
