package botarena

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// tap127_autotap_audit_internal_test.go is the auto-tapper lane's game
// audit (tap127): it plays arena games and, at every auto-paid cast,
// asks whether a card left in hand that the untapped board could have
// paid together with the cast is unpayable once the cast is paid. Each
// such strand is one line of JSON for a person to read: the cast, the
// sources it tapped, the held card and what was left. It is off unless
// TAP127_AUDIT=1:
//
//	TAP127_AUDIT=1 CMDCTRL_SCRYFALL_DUMP=<dump> TAP127_OUT=<file.jsonl> \
//	  TAP127_MODE=precon|wide|2hg|emperor|oathbreaker TAP127_SEED=127000 \
//	  TAP127_GAMES=4 [TAP127_TABLE=0 TAP127_FROM=1] go test -run TestTap127AutoTapAudit -timeout 3h ./internal/botarena
//
// The check is the engine's own: game.PriceCast prices each spell as
// CastSpell will, and the top-up planner the cast path pays with
// (AutoTapTopUpForEffectExcluding, which chains filter lands and Signets)
// answers "is this payable" before and after. Only a held card that could
// be cast in the same step is weighed (a sorcery beside a sorcery-speed
// cast, an instant always), and a board with mana left floating is
// skipped. Each strand says whether the move's own locked sources
// (legal's keep, the heuristic's ManaKeeper) already forced it
// (`joint_with_locks` false) and whether the policy re-priced the keep
// (`kept_prices`, so the locks shown are not the ones paid with). A strand
// with neither is the tapper's choice; it may still be policy (the
// sacrifice-last tier, ADR 0136: no life now for a held card; #9539's
// chains), so the reader sorts them.

type tap127Strand struct {
	Seed      uint64   `json:"seed"`
	Table     string   `json:"table"`
	Turn      int      `json:"turn"`
	Step      string   `json:"step"`
	Seat      int      `json:"seat"`
	Cast      string   `json:"cast"`
	CastCost  string   `json:"cast_cost"`
	X         int      `json:"x,omitempty"`
	Alt       string   `json:"alt,omitempty"`
	Kept      bool     `json:"kept_prices,omitempty"`
	Locked    []string `json:"locked,omitempty"`
	LockFault bool     `json:"joint_with_locks,omitempty"`
	Untapped  []string `json:"untapped_before"`
	Tapped    []string `json:"tapped"`
	Params    string   `json:"params"`
	Reason    string   `json:"reason,omitempty"`
	Hand      []string `json:"hand,omitempty"`
	Held      string   `json:"held"`
	HeldCost  string   `json:"held_cost"`
	HeldFast  bool     `json:"held_instant,omitempty"`
	Pool      int      `json:"pool_after,omitempty"`
	JointPlan []string `json:"joint_plan"`
}

type tap127Pending struct {
	seat     uuid.UUID
	seatIdx  int
	turnSeq  int
	step     game.Step
	cast     string
	castCost string
	x        int
	alt      string
	kept     bool
	params   string
	reason   string
	hand     []string
	locked   []string
	untapped map[uuid.UUID]string
	held     []tap127Held
}

type tap127Held struct {
	id    uuid.UUID
	name  string
	cost  game.ParsedCost
	str   string
	fast  bool
	joint []string
	// withLocks: the cast and this card pay together even with the
	// move's locked sources left out.
	withLocks bool
}

type tap127Watch struct {
	mu      sync.Mutex
	g       *game.Game
	seed    uint64
	table   string
	pending *tap127Pending
	casts   int
	checked int
	out     func(tap127Strand)
}

type tap127Seat struct {
	inner aiseat.Policy
	w     *tap127Watch
}

func (s *tap127Seat) Name() string          { return s.inner.Name() }
func (s *tap127Seat) Unwrap() aiseat.Policy { return s.inner }

func (s *tap127Seat) Decide(ctx context.Context, in aiseat.Input) (aiseat.Decision, error) {
	d, _, err := s.decide(ctx, in, false)
	return d, err
}

// DecideTraced is the arena's path (an observer is set): the wrapper
// must answer it too, or the runner unwraps to the policy inside.
func (s *tap127Seat) DecideTraced(ctx context.Context, in aiseat.Input) (aiseat.Decision, aiseat.Trace, error) {
	return s.decide(ctx, in, true)
}

func (s *tap127Seat) decide(ctx context.Context, in aiseat.Input, traced bool) (aiseat.Decision, aiseat.Trace, error) {
	s.w.settle()
	var (
		d   aiseat.Decision
		tr  = aiseat.Trace{HeuristicIndex: aiseat.Decline}
		err error
	)
	if t, ok := aiseat.Capability[aiseat.Tracer](s.inner); ok && traced {
		d, tr, err = t.DecideTraced(ctx, in)
	} else {
		d, err = s.inner.Decide(ctx, in)
	}
	if err != nil || d.Index < 0 || d.Index >= len(in.Moves) {
		return d, tr, err
	}
	m := in.Moves[d.Index]
	if m.Kind == legal.KindCast {
		s.w.before(in.Seat, m, len(d.KeepPrices) > 0, d.Reason)
	}
	return d, tr, err
}

type tap127CastWire struct {
	InstanceID      string   `json:"instance_id"`
	FromZone        string   `json:"from_zone"`
	AlternativeCost string   `json:"alternative_cost"`
	XValue          int      `json:"x_value"`
	Face            int      `json:"face"`
	OptionalCosts   []int    `json:"optional_costs"`
	Modes           []int    `json:"modes"`
	CostBranch      *int     `json:"cost_branch"`
	AutoTap         bool     `json:"auto_tap"`
	TapIDs          []string `json:"tap_ids"`
	DelveIDs        []string `json:"delve_ids"`
	AltCostIDs      []string `json:"alt_cost_ids"`
	PhyrexianLife   int      `json:"phyrexian_life"`
	Locked          []string `json:"locked_sources"`
}

func tap127Sum(a, b game.ParsedCost) game.ParsedCost {
	out := a
	out.Generic += b.Generic
	out.Required = append(append([]game.ColorRequirement(nil), a.Required...), b.Required...)
	out.HasPhyrexian = a.HasPhyrexian || b.HasPhyrexian
	out.HasSnow = a.HasSnow || b.HasSnow
	return out
}

// tap127Pays is the cast path's own answer (the top-up planner, which
// chains filter lands and Signets): can `seat` pay `cost` from its
// untapped sources, with `excluded` left alone.
func tap127Pays(g *game.Game, seat uuid.UUID, cost game.ParsedCost, excluded map[uuid.UUID]bool) bool {
	var ok bool
	g.ReadSnapshot(func() {
		ok = g.AutoTapTopUpForEffectExcluding(seat, cost, 0, game.ManaSpendContext{}, excluded)
	})
	return ok
}

func tap127Plain(c game.ParsedCost) bool {
	return c.SpendOnly == nil && c.SourceOnly == 0 && c.VarSlots == 0 && c.LandDrops == 0
}

func (w *tap127Watch) untapped(seat uuid.UUID) (map[uuid.UUID]string, int) {
	out := map[uuid.UUID]string{}
	pool := 0
	w.g.ReadSnapshot(func() {
		for _, c := range w.g.Battlefield.Cards {
			if c.Controller == seat && !c.Tapped {
				out[c.InstanceID] = c.Name
			}
		}
		if p := w.g.PlayerByIDForEffect(seat); p != nil {
			pool = p.ManaPool.Total()
		}
	})
	return out, pool
}

func (w *tap127Watch) before(seat uuid.UUID, m legal.Move, kept bool, reason string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.pending = nil
	var p tap127CastWire
	if json.Unmarshal(m.Params, &p) != nil || !p.AutoTap || len(p.TapIDs) > 0 || len(p.DelveIDs) > 0 ||
		len(p.AltCostIDs) > 0 || p.PhyrexianLife > 0 {
		return
	}
	id, err := uuid.Parse(p.InstanceID)
	if err != nil {
		return
	}
	g := w.g
	var (
		card    game.Card
		found   bool
		hand    []game.Card
		turnSeq int
		step    game.Step
		seatIdx int
		// sorcerySpeed: a held sorcery could be cast in this step, so
		// mana the cast's sources make for it does not empty first.
		sorcerySpeed bool
	)
	g.ReadSnapshot(func() {
		pl := g.PlayerByIDForEffect(seat)
		if pl == nil {
			return
		}
		seatIdx = pl.Seat
		turnSeq, step = g.Turn.Seq, g.Turn.Step
		sorcerySpeed = g.Turn.ActiveSeat == pl.Seat && (step == game.StepPrecombatMain || step == game.StepPostcombatMain)
		hand = append(hand, pl.Hand.Cards...)
		for _, c := range hand {
			if c.InstanceID == id {
				card, found = c, true
			}
		}
		if !found {
			for _, c := range pl.Command.Cards {
				if c.InstanceID == id {
					card, found = c, true
				}
			}
		}
	})
	if !found {
		return
	}
	params := game.CastSpellParams{FromZone: p.FromZone, AlternativeCost: p.AlternativeCost, XValue: p.XValue, Face: p.Face, OptionalCosts: p.OptionalCosts, CostBranch: p.CostBranch, Modes: p.Modes}
	price, err := g.PriceCast(seat, card, params)
	if err != nil || !tap127Plain(price.Total) {
		return
	}
	castCost := price.Total.SettleX(p.XValue)
	w.casts++
	untapped, _ := w.untapped(seat)
	pend := &tap127Pending{seat: seat, seatIdx: seatIdx, turnSeq: turnSeq, step: step, cast: card.Name, castCost: price.Paid,
		x: p.XValue, alt: p.AlternativeCost, kept: kept, untapped: untapped, params: string(m.Params), reason: reason}
	for _, h := range hand {
		pend.hand = append(pend.hand, h.Name+" "+h.ManaCost)
	}
	locks := map[uuid.UUID]bool{}
	for _, l := range p.Locked {
		if lid, err := uuid.Parse(l); err == nil {
			locks[lid] = true
			pend.locked = append(pend.locked, untapped[lid])
		}
	}
	for _, h := range hand {
		if h.InstanceID == id || h.ManaCost == "" || strings.Contains(h.TypeLine, "Land") {
			continue
		}
		if !sorcerySpeed && !strings.Contains(h.TypeLine, "Instant") {
			continue
		}
		hp, err := g.PriceCast(seat, h, game.CastSpellParams{FromZone: "hand"})
		if err != nil || !tap127Plain(hp.Total) || hp.Total.ManaValue() == 0 {
			continue
		}
		hc := hp.Total.SettleX(0)
		if !tap127Pays(g, seat, tap127Sum(castCost, hc), nil) {
			continue
		}
		var names []string
		if plan, ok := g.AutoTapForCost(seat, tap127Sum(castCost, hc), 0); ok {
			for _, pid := range plan {
				names = append(names, untapped[pid])
			}
		}
		sort.Strings(names)
		withLocks := len(locks) == 0 || tap127Pays(g, seat, tap127Sum(castCost, hc), locks)
		pend.held = append(pend.held, tap127Held{id: h.InstanceID, name: h.Name, cost: hc, str: hp.Paid,
			fast: strings.Contains(h.TypeLine, "Instant"), joint: names, withLocks: withLocks})
	}
	if len(pend.held) > 0 {
		w.pending = pend
	}
}

// settle reads the board after the cast the last decision made: each
// held card the cast could have been paid beside that is still in hand
// and is now unpayable is a strand.
func (w *tap127Watch) settle() {
	w.mu.Lock()
	defer w.mu.Unlock()
	pend := w.pending
	w.pending = nil
	if pend == nil {
		return
	}
	g := w.g
	var (
		turnSeq int
		step    game.Step
		inHand  = map[uuid.UUID]bool{}
		onStack bool
	)
	g.ReadSnapshot(func() {
		turnSeq, step = g.Turn.Seq, g.Turn.Step
		if pl := g.PlayerByIDForEffect(pend.seat); pl != nil {
			for _, c := range pl.Hand.Cards {
				inHand[c.InstanceID] = true
			}
		}
		onStack = len(g.Stack.Cards) > 0
	})
	if turnSeq != pend.turnSeq || step != pend.step || !onStack {
		return
	}
	now, pool := w.untapped(pend.seat)
	for id := range now {
		if _, ok := pend.untapped[id]; !ok {
			return // a source came in: not the same board
		}
	}
	var tapped []string
	for id, n := range pend.untapped {
		if _, ok := now[id]; !ok {
			tapped = append(tapped, n)
		}
	}
	if len(tapped) == 0 {
		return
	}
	sort.Strings(tapped)
	var before []string
	for _, n := range pend.untapped {
		before = append(before, n)
	}
	sort.Strings(before)
	w.checked++
	for _, h := range pend.held {
		if !inHand[h.id] {
			continue
		}
		if pool > 0 || tap127Pays(g, pend.seat, h.cost, nil) {
			continue // mana left floating may pay it; the reader can't tell
		}
		w.out(tap127Strand{Seed: w.seed, Table: w.table, Turn: pend.turnSeq, Step: string(pend.step), Seat: pend.seatIdx,
			Cast: pend.cast, CastCost: pend.castCost, X: pend.x, Alt: pend.alt, Kept: pend.kept, Locked: pend.locked, Params: pend.params, Reason: pend.reason, Hand: pend.hand, LockFault: h.withLocks, Untapped: before, Tapped: tapped,
			Held: h.name, HeldCost: h.str, HeldFast: h.fast, Pool: pool, JointPlan: h.joint})
	}
}

func TestTap127AutoTapAudit(t *testing.T) {
	if os.Getenv("TAP127_AUDIT") == "" {
		t.Skip("auto-tapper audit: set TAP127_AUDIT=1 to run")
	}
	dump := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if dump == "" {
		t.Skip("needs CMDCTRL_SCRYFALL_DUMP")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(dump); err != nil {
		t.Fatal(err)
	}
	game.OracleRulesText = deck.NewCollection(idx).OracleRulesText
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
	seed0 := uint64(envInt("TAP127_SEED", 127000))
	games := envInt("TAP127_GAMES", 4)
	mode := os.Getenv("TAP127_MODE")
	var tables [][]string
	base := Config{Games: 1, Lockstep: true, Rotate: true, Index: idx, TurnBudget: 40, Wall: 20 * time.Minute}
	switch mode {
	case "", "precon":
		tables = PreconStrengthTables
	case "wide":
		tables = append(append([][]string{}, WideStrengthTables...), DefaultStrengthTables...)
	case "2hg":
		base.TwoHeadedGiant = true
		tables = [][]string{PreconStrengthTables[1], PreconStrengthTables[3], WideStrengthTables[0]}
	case "emperor":
		base.Emperor = true
		tables = [][]string{
			{"m3c-tricky-terrain", "otc-most-wanted", "lcc-blood-rites", "dsc-death-toll", "mkc-blame-game", "blc-family-matters"},
			{"atraxa-superfriends", "jund-landfall", "azorius-counters", "golgari-reanimator", "m3c-creative-energy", "otc-desert-bloom"},
		}
	case "oathbreaker":
		base.Format = game.FormatOathbreaker
		base.StartingLife = 20
		tables = [][]string{
			{"oathbreaker-chandra-bolt", "oathbreaker-tezzeret-counterspell"},
			{"oathbreaker-kenrith-partners", "oathbreaker-liliana-grasp", "oathbreaker-garruk-overrun", "oathbreaker-elspeth-swords"},
		}
	default:
		t.Fatalf("TAP127_MODE %q", mode)
	}
	base.Runner.BlockGrace = -1
	out, err := os.Create(os.Getenv("TAP127_OUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	var outMu sync.Mutex
	enc := json.NewEncoder(out)
	var totalCasts, totalChecked, totalStrands, rejected, fallbacks, stalls int
	onlyTable := envInt("TAP127_TABLE", -1)
	from := envInt("TAP127_FROM", 0)
	for ti, tbl := range tables {
		if onlyTable >= 0 && ti != onlyTable {
			continue
		}
		for gi := from; gi < games; gi++ {
			seed := seed0 + uint64(ti*100+gi)
			cfg := base
			seats := make([]SeatSpec, len(tbl))
			for i, d := range tbl {
				seats[i] = SeatSpec{Tier: tiers.Heuristic, Deck: d}
			}
			cfg.Seats = seats
			name := fmt.Sprintf("%s/t%d", mode, ti)
			w := &tap127Watch{seed: seed, table: name}
			w.out = func(s tap127Strand) {
				outMu.Lock()
				defer outMu.Unlock()
				totalStrands++
				_ = enc.Encode(s)
			}
			cfg.onGame = func(g *game.Game) { w.g = g }
			cfg.wrapSeat = func(_ int, p aiseat.Policy) aiseat.Policy { return &tap127Seat{inner: p, w: w} }
			order := Order(len(tbl), gi, true)
			res, err := Play(context.Background(), cfg, seed, order)
			if err != nil {
				t.Errorf("%s seed %d: %v", name, seed, err)
				continue
			}
			for _, s := range res.Seats {
				rejected += int(s.Runner.Rejected)
				fallbacks += int(s.Runner.Fallbacks)
			}
			if res.Stalled {
				stalls++
			}
			totalCasts += w.casts
			totalChecked += w.checked
			t.Logf("%s seed %d: turns %d, casts %d, checked %d", name, seed, res.Turns, w.casts, w.checked)
		}
	}
	t.Logf("TOTAL mode %s: casts %d, checked %d, strands %d, rejected %d, fallbacks %d, stalls %d",
		mode, totalCasts, totalChecked, totalStrands, rejected, fallbacks, stalls)
}
